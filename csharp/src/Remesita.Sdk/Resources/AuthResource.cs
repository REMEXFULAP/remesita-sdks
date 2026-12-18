using Remesita.Sdk.Http;
using Remesita.Sdk.Models;

namespace Remesita.Sdk.Resources;

/// <summary>
/// Authentication resource (<c>POST /rest/v1/auth</c>).
/// </summary>
public sealed class AuthResource
{
    private readonly RemesitaHttpClient _http;

    internal AuthResource(RemesitaHttpClient http)
    {
        _http = http;
    }

    public async Task<AuthResult> AuthenticateAsync(
        string? apiKey = null,
        string? apiSecret = null,
        CancellationToken cancellationToken = default)
    {
        var obj = await _http.AuthenticateAsync(apiKey, apiSecret, cancellationToken).ConfigureAwait(false);
        return AuthResult.FromJson(obj);
    }
}
