namespace Remesita.Sdk;

/// <summary>
/// Configuration options for <see cref="RemesitaClient"/>.
/// </summary>
public sealed class RemesitaOptions
{
    public const string DefaultBaseUrl = "https://api.remesita.com";

    /// <summary>
    /// Base URL for the Remesita REST API. Defaults to https://api.remesita.com.
    /// </summary>
    public string BaseUrl { get; set; } = DefaultBaseUrl;

    /// <summary>
    /// Merchant or customer API key used for lazy authentication.
    /// </summary>
    public string? ApiKey { get; set; }

    /// <summary>
    /// Merchant or customer API secret used for lazy authentication.
    /// </summary>
    public string? ApiSecret { get; set; }

    /// <summary>
    /// Pre-acquired access token (any leading "Bearer " prefix is stripped automatically).
    /// </summary>
    public string? AccessToken { get; set; }

    /// <summary>
    /// Per-request timeout. Defaults to 30 seconds.
    /// </summary>
    public TimeSpan Timeout { get; set; } = TimeSpan.FromSeconds(30);

    /// <summary>
    /// Maximum number of retries on HTTP 429 rate-limit responses. Defaults to 3.
    /// </summary>
    public int MaxRetries { get; set; } = 3;

    /// <summary>
    /// Optional custom <see cref="HttpMessageHandler"/> for testing or proxy customization.
    /// </summary>
    public HttpMessageHandler? HttpMessageHandler { get; set; }

    /// <summary>
    /// Optional pre-configured <see cref="HttpClient"/>.
    /// </summary>
    public HttpClient? HttpClient { get; set; }

    /// <summary>
    /// Optional delay delegate used between HTTP 429 retries (injectable for deterministic tests).
    /// </summary>
    public Func<TimeSpan, CancellationToken, Task>? Sleeper { get; set; }
}
