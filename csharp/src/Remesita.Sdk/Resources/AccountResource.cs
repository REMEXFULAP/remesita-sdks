using System.Text.Json.Nodes;
using Remesita.Sdk.Http;

namespace Remesita.Sdk.Resources;

/// <summary>
/// Account, profile, business units, balance, and limits resource.
/// </summary>
public sealed class AccountResource
{
    private readonly RemesitaHttpClient _http;

    internal AccountResource(RemesitaHttpClient http)
    {
        _http = http;
    }

    public async Task<JsonObject> GetProfileAsync(CancellationToken cancellationToken = default)
    {
        var res = await _http.RequestAsync(HttpMethod.Get, "/rest/v1/me", cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> UpdateProfileAsync(
        string? name = null,
        string? gender = null,
        string? countryIso = null,
        string? phone = null,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject();
        if (name is not null) body["name"] = name;
        if (gender is not null) body["gender"] = gender;
        if (countryIso is not null) body["countryIso"] = countryIso;
        if (phone is not null) body["phone"] = phone;

        var res = await _http.RequestAsync(HttpMethod.Patch, "/rest/v1/me", body: body, cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonArray> ListBusinessesAsync(CancellationToken cancellationToken = default)
    {
        var res = await _http.RequestAsync(HttpMethod.Get, "/rest/v1/business", cancellationToken: cancellationToken).ConfigureAwait(false);
        if (res is JsonArray arr)
        {
            return arr;
        }
        if (res is JsonObject obj && obj["items"] is JsonArray items)
        {
            return items;
        }
        return new JsonArray();
    }

    public async Task<JsonObject> LookupByCodeAsync(string code, CancellationToken cancellationToken = default)
    {
        var encoded = Uri.EscapeDataString(code);
        var res = await _http.RequestAsync(HttpMethod.Get, $"/rest/v1/user/lookup-code/{encoded}", cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> GetBalanceAsync(CancellationToken cancellationToken = default)
    {
        var res = await _http.RequestAsync(HttpMethod.Get, "/rest/v1/balance", cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> GetLimitsAsync(string? locale = null, CancellationToken cancellationToken = default)
    {
        var query = locale is null ? null : new Dictionary<string, string?> { ["locale"] = locale };
        var res = await _http.RequestAsync(HttpMethod.Get, "/rest/v1/limits", query: query, cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    private static JsonObject AsObject(JsonNode? node) =>
        node as JsonObject ?? new JsonObject { ["data"] = node?.DeepClone() };
}
