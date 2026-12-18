using System.Globalization;
using System.Text.Json.Nodes;
using Remesita.Sdk.Http;

namespace Remesita.Sdk.Resources;

/// <summary>
/// Wallet summary, transactions, export, P2P/C2C transfer, and cancellation.
/// </summary>
public sealed class WalletResource
{
    private readonly RemesitaHttpClient _http;

    internal WalletResource(RemesitaHttpClient http)
    {
        _http = http;
    }

    public async Task<JsonObject> GetSummaryAsync(CancellationToken cancellationToken = default)
    {
        var res = await _http.RequestAsync(HttpMethod.Get, "/rest/v1/wallet", cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> ListTransactionsAsync(
        int pg = 1,
        int pgSize = 25,
        int? walletId = null,
        string? balanceType = null,
        string? currency = null,
        string? q = null,
        string? from = null,
        string? to = null,
        CancellationToken cancellationToken = default)
    {
        var query = new Dictionary<string, string?>();
        if (walletId is not null) query["walletId"] = walletId.Value.ToString(CultureInfo.InvariantCulture);
        if (balanceType is not null) query["balanceType"] = balanceType;
        if (currency is not null) query["currency"] = currency;
        if (q is not null) query["q"] = q;
        if (from is not null) query["from"] = from;
        if (to is not null) query["to"] = to;

        var res = await _http.RequestAsync(
            HttpMethod.Get,
            $"/rest/v1/wallet/transactions/{pg.ToString(CultureInfo.InvariantCulture)}/{pgSize.ToString(CultureInfo.InvariantCulture)}",
            query: query.Count > 0 ? query : null,
            cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> ExportTransactionsAsync(
        string? format = null,
        string? email = null,
        string? balanceType = null,
        string? currency = null,
        string? q = null,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject();
        if (format is not null) body["format"] = format;
        if (email is not null) body["email"] = email;
        if (balanceType is not null) body["balanceType"] = balanceType;
        if (currency is not null) body["currency"] = currency;
        if (q is not null) body["q"] = q;

        var res = await _http.RequestAsync(
            HttpMethod.Post,
            "/rest/v1/wallet/transactions/export",
            body: body.Count > 0 ? body : null,
            cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    /// <summary>
    /// Calls <c>POST /rest/v1/wallet/transfer/{uid}</c> with optional TOTP headers:
    /// <c>x-totp-code</c>, <c>x-totp-seed</c>, and <c>x-transfer-autorization-code</c>.
    /// </summary>
    public async Task<JsonObject> TransferAsync(
        string uid,
        decimal amount,
        string? memo = null,
        string? bid = null,
        string? speed = null,
        string? @ref = null,
        string? sess = null,
        string? totpCode = null,
        string? totpSeed = null,
        string? transferAuthorizationCode = null,
        CancellationToken cancellationToken = default)
    {
        var encodedUid = Uri.EscapeDataString(uid);
        var body = new JsonObject
        {
            ["amount"] = amount,
        };
        if (memo is not null) body["memo"] = memo;
        if (bid is not null) body["bid"] = bid;
        if (speed is not null) body["speed"] = speed;
        if (@ref is not null) body["ref"] = @ref;
        if (sess is not null) body["sess"] = sess;
        if (totpCode is not null) body["totpCode"] = totpCode;

        var headers = new Dictionary<string, string?>();
        if (!string.IsNullOrEmpty(totpCode)) headers["x-totp-code"] = totpCode;
        if (!string.IsNullOrEmpty(totpSeed)) headers["x-totp-seed"] = totpSeed;
        if (!string.IsNullOrEmpty(transferAuthorizationCode))
        {
            headers["x-transfer-autorization-code"] = transferAuthorizationCode;
        }

        var res = await _http.RequestAsync(
            HttpMethod.Post,
            $"/rest/v1/wallet/transfer/{encodedUid}",
            body: body,
            headers: headers.Count > 0 ? headers : null,
            cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> CancelTransferAsync(string tid, CancellationToken cancellationToken = default)
    {
        var encodedTid = Uri.EscapeDataString(tid);
        var res = await _http.RequestAsync(
            HttpMethod.Delete,
            $"/rest/v1/wallet/transfer/{encodedTid}/cancel",
            cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    private static JsonObject AsObject(JsonNode? node) =>
        node as JsonObject ?? new JsonObject { ["data"] = node?.DeepClone() };
}
