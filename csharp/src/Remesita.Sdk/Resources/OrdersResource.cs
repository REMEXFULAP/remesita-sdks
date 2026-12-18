using System.Globalization;
using System.Text.Json.Nodes;
using Remesita.Sdk.Http;

namespace Remesita.Sdk.Resources;

/// <summary>
/// Disbursement / service orders, quotations, P2P operations, and delivery zones.
/// </summary>
public sealed class OrdersResource
{
    private readonly RemesitaHttpClient _http;

    internal OrdersResource(RemesitaHttpClient http)
    {
        _http = http;
    }

    public async Task<JsonObject> CreateAsync(
        string businessUnitId,
        string sku,
        decimal recipientAmount,
        string recipientAccount,
        string recipientName,
        string recipientPhone,
        string? recipientIdNumber = null,
        string? recipientEmail = null,
        string? recipientIso = null,
        string? recipientRelationship = null,
        string? reference = null,
        string? paymentMethod = null,
        string? senderName = null,
        string? senderPhone = null,
        string? senderEmail = null,
        string? speed = null,
        string? packageId = null,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject
        {
            ["businessUnitId"] = businessUnitId,
            ["sku"] = sku,
            ["recipientAmount"] = recipientAmount,
            ["recipientAccount"] = recipientAccount,
            ["recipientName"] = recipientName,
            ["recipientPhone"] = recipientPhone,
        };
        if (recipientIdNumber is not null) body["recipientIdNumber"] = recipientIdNumber;
        if (recipientEmail is not null) body["recipientEmail"] = recipientEmail;
        if (recipientIso is not null) body["recipientIso"] = recipientIso;
        if (recipientRelationship is not null) body["recipientRelationship"] = recipientRelationship;
        if (reference is not null) body["reference"] = reference;
        if (paymentMethod is not null) body["paymentMethod"] = paymentMethod;
        if (senderName is not null) body["senderName"] = senderName;
        if (senderPhone is not null) body["senderPhone"] = senderPhone;
        if (senderEmail is not null) body["senderEmail"] = senderEmail;
        if (speed is not null) body["speed"] = speed;
        if (packageId is not null) body["packageId"] = packageId;

        var res = await _http.RequestAsync(HttpMethod.Put, "/rest/v1/operation/order", body: body, cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> GetAsync(string reference, CancellationToken cancellationToken = default)
    {
        var encoded = Uri.EscapeDataString(reference);
        var res = await _http.RequestAsync(HttpMethod.Get, $"/rest/v1/operation/order/{encoded}", cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> QuoteAsync(
        string sku,
        decimal recipientAmount,
        string? businessUnitId = null,
        string? paymentMethod = null,
        string? recipientIso = null,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject
        {
            ["sku"] = sku,
            ["recipientAmount"] = recipientAmount,
        };
        if (businessUnitId is not null) body["businessUnitId"] = businessUnitId;
        if (paymentMethod is not null) body["paymentMethod"] = paymentMethod;
        if (recipientIso is not null) body["recipientIso"] = recipientIso;

        var res = await _http.RequestAsync(HttpMethod.Post, "/rest/v1/operation/budget", body: body, cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public Task<JsonObject> BudgetAsync(
        string sku,
        decimal recipientAmount,
        string? businessUnitId = null,
        string? paymentMethod = null,
        string? recipientIso = null,
        CancellationToken cancellationToken = default) =>
        QuoteAsync(sku, recipientAmount, businessUnitId, paymentMethod, recipientIso, cancellationToken);

    public async Task<JsonObject> ListP2pAsync(
        int? pg = null,
        int? pgSize = null,
        string? start = null,
        string? end = null,
        CancellationToken cancellationToken = default)
    {
        var query = new Dictionary<string, string?>();
        if (pg is not null) query["pg"] = pg.Value.ToString(CultureInfo.InvariantCulture);
        if (pgSize is not null) query["pgSize"] = pgSize.Value.ToString(CultureInfo.InvariantCulture);
        if (start is not null) query["start"] = start;
        if (end is not null) query["end"] = end;

        var res = await _http.RequestAsync(
            HttpMethod.Get,
            "/rest/v1/operation/p2p",
            query: query.Count > 0 ? query : null,
            cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonNode?> GetDeliveryZonesAsync(
        string iso2,
        string? currency = null,
        string? sku = null,
        CancellationToken cancellationToken = default)
    {
        var encoded = Uri.EscapeDataString(iso2);
        var query = new Dictionary<string, string?>();
        if (currency is not null) query["currency"] = currency;
        if (sku is not null) query["sku"] = sku;

        return await _http.RequestAsync(
            HttpMethod.Get,
            $"/rest/v1/operation/delivery-zone/{encoded}",
            query: query.Count > 0 ? query : null,
            requiresAuth: false,
            cancellationToken: cancellationToken).ConfigureAwait(false);
    }

    private static JsonObject AsObject(JsonNode? node) =>
        node as JsonObject ?? new JsonObject { ["data"] = node?.DeepClone() };
}
