using System.Net.Http.Headers;
using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;
using System.Text.RegularExpressions;
using Remesita.Sdk.Exceptions;

namespace Remesita.Sdk.Http;

/// <summary>
/// Internal HTTP transport pipeline implementing Bearer normalization, lazy authentication,
/// single-retry on HTTP 401, bounded HTTP 429 backoff honoring <c>Retry-After</c>,
/// request timeouts, and soft-200 error mapping.
/// </summary>
public sealed class RemesitaHttpClient : IDisposable
{
    private static readonly Regex BearerPrefixRegex = new(@"^bearer\s+", RegexOptions.IgnoreCase | RegexOptions.Compiled);
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.CamelCase,
    };

    private readonly HttpClient _httpClient;
    private readonly bool _ownsHttpClient;
    private readonly TimeSpan _timeout;
    private readonly int _maxRetries;
    private readonly Func<TimeSpan, CancellationToken, Task> _sleeper;
    private readonly SemaphoreSlim _authLock = new(1, 1);

    private string? _accessToken;

    public string BaseUrl { get; }
    public string? ApiKey { get; }
    public string? ApiSecret { get; }

    public string? AccessToken => _accessToken;

    public bool HasCredentials =>
        !string.IsNullOrWhiteSpace(ApiKey) && !string.IsNullOrWhiteSpace(ApiSecret);

    public RemesitaHttpClient(RemesitaOptions options)
    {
        ArgumentNullException.ThrowIfNull(options);

        BaseUrl = NormalizeBaseUrl(options.BaseUrl);
        ApiKey = options.ApiKey;
        ApiSecret = options.ApiSecret;
        _accessToken = NormalizeBearerToken(options.AccessToken);
        _timeout = options.Timeout <= TimeSpan.Zero ? TimeSpan.FromSeconds(30) : options.Timeout;
        _maxRetries = Math.Max(0, options.MaxRetries);
        _sleeper = options.Sleeper ?? ((delay, ct) => Task.Delay(delay, ct));

        if (options.HttpClient is not null)
        {
            _httpClient = options.HttpClient;
            _ownsHttpClient = false;
        }
        else if (options.HttpMessageHandler is not null)
        {
            _httpClient = new HttpClient(options.HttpMessageHandler, disposeHandler: false)
            {
                Timeout = Timeout.InfiniteTimeSpan,
            };
            _ownsHttpClient = true;
        }
        else
        {
            _httpClient = new HttpClient
            {
                Timeout = Timeout.InfiniteTimeSpan,
            };
            _ownsHttpClient = true;
        }
    }

    public static string? NormalizeBearerToken(string? token)
    {
        if (string.IsNullOrWhiteSpace(token))
        {
            return null;
        }

        var cleaned = token.Trim();
        while (BearerPrefixRegex.IsMatch(cleaned))
        {
            cleaned = BearerPrefixRegex.Replace(cleaned, string.Empty, 1).Trim();
        }

        return string.IsNullOrEmpty(cleaned) ? null : cleaned;
    }

    public void SetAccessToken(string? token)
    {
        _accessToken = NormalizeBearerToken(token);
    }

    public async Task<JsonObject> AuthenticateAsync(
        string? apiKey = null,
        string? apiSecret = null,
        CancellationToken cancellationToken = default)
    {
        var effectiveKey = (apiKey ?? ApiKey)?.Trim();
        var effectiveSecret = (apiSecret ?? ApiSecret)?.Trim();
        if (string.IsNullOrEmpty(effectiveKey) || string.IsNullOrEmpty(effectiveSecret))
        {
            throw new AuthenticationException("Missing ApiKey or ApiSecret for authentication.");
        }

        var payload = new JsonObject
        {
            ["api_key"] = effectiveKey,
            ["api_secret"] = effectiveSecret,
        };

        var node = await RequestAsync(
            HttpMethod.Post,
            "/rest/v1/auth",
            body: payload,
            requiresAuth: false,
            allow401Retry: false,
            cancellationToken: cancellationToken).ConfigureAwait(false);

        if (node is not JsonObject obj)
        {
            throw new AuthenticationException("Unexpected authentication response payload.");
        }

        var rawToken = (obj["accessToken"] ?? obj["token"])?.ToString();
        var normalized = NormalizeBearerToken(rawToken);
        if (normalized is not null)
        {
            _accessToken = normalized;
            obj["accessToken"] = normalized;
        }

        return obj;
    }

    private async Task EnsureAuthenticatedAsync(bool forceRefresh, CancellationToken cancellationToken)
    {
        await _authLock.WaitAsync(cancellationToken).ConfigureAwait(false);
        try
        {
            if (!forceRefresh && _accessToken is not null)
            {
                return;
            }

            await AuthenticateAsync(cancellationToken: cancellationToken).ConfigureAwait(false);
        }
        finally
        {
            _authLock.Release();
        }
    }

    public async Task<JsonNode?> RequestAsync(
        HttpMethod method,
        string path,
        IDictionary<string, string?>? query = null,
        JsonNode? body = null,
        IDictionary<string, string?>? headers = null,
        bool requiresAuth = true,
        bool allow401Retry = true,
        CancellationToken cancellationToken = default)
    {
        if (requiresAuth && _accessToken is null && HasCredentials)
        {
            await EnsureAuthenticatedAsync(forceRefresh: false, cancellationToken).ConfigureAwait(false);
        }

        var uri = BuildUri(path, query);
        var encodedBody = body?.ToJsonString(JsonOptions);

        var did401Refresh = false;
        var rateLimitAttempt = 0;

        while (true)
        {
            using var requestMessage = new HttpRequestMessage(method, uri);
            requestMessage.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));
            requestMessage.Headers.TryAddWithoutValidation("User-Agent", "remesita-sdk-csharp/1.0.0");

            if (requiresAuth && _accessToken is not null)
            {
                requestMessage.Headers.Authorization = new AuthenticationHeaderValue("Bearer", _accessToken);
            }

            if (headers is not null)
            {
                foreach (var kv in headers)
                {
                    if (!string.IsNullOrEmpty(kv.Value))
                    {
                        requestMessage.Headers.TryAddWithoutValidation(kv.Key, kv.Value);
                    }
                }
            }

            if (encodedBody is not null)
            {
                requestMessage.Content = new StringContent(encodedBody, Encoding.UTF8, "application/json");
            }

            using var timeoutCts = CancellationTokenSource.CreateLinkedTokenSource(cancellationToken);
            timeoutCts.CancelAfter(_timeout);

            using var response = await _httpClient.SendAsync(requestMessage, timeoutCts.Token).ConfigureAwait(false);
            var statusCode = (int)response.StatusCode;

            if (statusCode == 401 && requiresAuth && allow401Retry && !did401Refresh && HasCredentials)
            {
                did401Refresh = true;
                await EnsureAuthenticatedAsync(forceRefresh: true, cancellationToken).ConfigureAwait(false);
                continue;
            }

            var retryAfter = ParseRetryAfter(response);
            if (statusCode == 429 && rateLimitAttempt < _maxRetries)
            {
                rateLimitAttempt++;
                await _sleeper(retryAfter ?? TimeSpan.FromSeconds(1), cancellationToken).ConfigureAwait(false);
                continue;
            }

            var rawBody = await response.Content.ReadAsStringAsync(timeoutCts.Token).ConfigureAwait(false);
            var decoded = TryParseJson(rawBody);
            var payloadObj = decoded as JsonObject;

            if (statusCode < 200 || statusCode >= 300)
            {
                throw RemesitaException.FromResponse(statusCode, payloadObj, rawBody, retryAfter);
            }

            if (payloadObj is not null &&
                payloadObj.TryGetPropertyValue("success", out var successNode) &&
                successNode is JsonValue successVal &&
                successVal.TryGetValue<bool>(out var successBool) &&
                !successBool)
            {
                throw RemesitaException.FromResponse(statusCode, payloadObj, rawBody, retryAfter);
            }

            return decoded;
        }
    }

    private Uri BuildUri(string path, IDictionary<string, string?>? query)
    {
        var normalizedPath = path.StartsWith('/') ? path : "/" + path;
        var sb = new StringBuilder(BaseUrl).Append(normalizedPath);

        if (query is not null && query.Count > 0)
        {
            var first = true;
            foreach (var kv in query)
            {
                if (kv.Value is null) continue;
                sb.Append(first ? '?' : '&');
                first = false;
                sb.Append(Uri.EscapeDataString(kv.Key));
                sb.Append('=');
                sb.Append(Uri.EscapeDataString(kv.Value));
            }
        }

        return new Uri(sb.ToString(), UriKind.Absolute);
    }

    private static string NormalizeBaseUrl(string? raw)
    {
        var trimmed = string.IsNullOrWhiteSpace(raw) ? RemesitaOptions.DefaultBaseUrl : raw.Trim();
        return trimmed.TrimEnd('/');
    }

    private static TimeSpan? ParseRetryAfter(HttpResponseMessage response)
    {
        var retryAfter = response.Headers.RetryAfter;
        if (retryAfter?.Delta is not null)
        {
            return retryAfter.Delta.Value < TimeSpan.Zero ? TimeSpan.Zero : retryAfter.Delta.Value;
        }

        if (retryAfter?.Date is not null)
        {
            var diff = retryAfter.Date.Value - DateTimeOffset.UtcNow;
            return diff < TimeSpan.Zero ? TimeSpan.Zero : diff;
        }

        if (response.Headers.TryGetValues("Retry-After", out var values))
        {
            var first = values.FirstOrDefault()?.Trim();
            if (!string.IsNullOrEmpty(first) && double.TryParse(first, out var seconds) && double.IsFinite(seconds))
            {
                return seconds <= 0 ? TimeSpan.Zero : TimeSpan.FromSeconds(seconds);
            }
        }

        return null;
    }

    private static JsonNode? TryParseJson(string rawBody)
    {
        var trimmed = rawBody.Trim();
        if (string.IsNullOrEmpty(trimmed))
        {
            return new JsonObject();
        }

        try
        {
            return JsonNode.Parse(trimmed);
        }
        catch (JsonException)
        {
            return null;
        }
    }

    public void Dispose()
    {
        _authLock.Dispose();
        if (_ownsHttpClient)
        {
            _httpClient.Dispose();
        }
    }
}
