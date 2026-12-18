using System.Globalization;
using System.Text.Json.Nodes;
using Remesita.Sdk.Http;

namespace Remesita.Sdk.Resources;

/// <summary>
/// Hosted checkout payment links resource.
/// </summary>
public sealed class PaymentLinksResource
{
    private readonly RemesitaHttpClient _http;

    internal PaymentLinksResource(RemesitaHttpClient http)
    {
        _http = http;
    }

    public async Task<JsonObject> CreateAsync(
        string concept,
        string? businessUnitId = null,
        decimal? amount = null,
        string? ipnUrl = null,
        string? successUrl = null,
        string? cancelUrl = null,
        string? customId = null,
        string? payerName = null,
        string? payerPhone = null,
        string? payerEmail = null,
        string? collectionAccount = null,
        string? feeAssumedBy = null,
        IEnumerable<string>? methods = null,
        bool? allowTips = null,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject
        {
            ["concept"] = concept,
        };
        if (businessUnitId is not null) body["businessUnitId"] = businessUnitId;
        if (amount is not null) body["amount"] = amount.Value;
        if (ipnUrl is not null) body["ipnUrl"] = ipnUrl;
        if (successUrl is not null) body["successUrl"] = successUrl;
        if (cancelUrl is not null) body["cancelUrl"] = cancelUrl;
        if (customId is not null) body["customId"] = customId;
        if (payerName is not null) body["payerName"] = payerName;
        if (payerPhone is not null) body["payerPhone"] = payerPhone;
        if (payerEmail is not null) body["payerEmail"] = payerEmail;
        if (collectionAccount is not null) body["collectionAccount"] = collectionAccount;
        if (feeAssumedBy is not null) body["feeAssumedBy"] = feeAssumedBy;
        if (methods is not null)
        {
            var arr = new JsonArray();
            foreach (var m in methods)
            {
                arr.Add(m);
            }
            body["methods"] = arr;
        }
        if (allowTips is not null) body["allowTips"] = allowTips.Value;

        var res = await _http.RequestAsync(HttpMethod.Post, "/rest/v1/payment-link", body: body, cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonNode?> ListAsync(
        string businessUnitIdOrWallet,
        int? pg = null,
        int? pgSize = null,
        CancellationToken cancellationToken = default)
    {
        var encoded = Uri.EscapeDataString(businessUnitIdOrWallet);
        var query = new Dictionary<string, string?>();
        if (pg is not null) query["pg"] = pg.Value.ToString(CultureInfo.InvariantCulture);
        if (pgSize is not null) query["pgSize"] = pgSize.Value.ToString(CultureInfo.InvariantCulture);

        return await _http.RequestAsync(
            HttpMethod.Get,
            $"/rest/v1/payment/{encoded}/links",
            query: query.Count > 0 ? query : null,
            cancellationToken: cancellationToken).ConfigureAwait(false);
    }

    public async Task<JsonObject> DeleteAsync(
        string businessUnitId,
        string id,
        CancellationToken cancellationToken = default)
    {
        var encodedBiz = Uri.EscapeDataString(businessUnitId);
        var encodedId = Uri.EscapeDataString(id);
        var res = await _http.RequestAsync(
            HttpMethod.Delete,
            $"/rest/v1/payment/{encodedBiz}/link/{encodedId}",
            cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    private static JsonObject AsObject(JsonNode? node) =>
        node as JsonObject ?? new JsonObject { ["data"] = node?.DeepClone() };
}
