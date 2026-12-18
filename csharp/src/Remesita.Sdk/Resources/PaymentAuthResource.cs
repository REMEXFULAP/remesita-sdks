using System.Text.Json;
using System.Text.Json.Nodes;
using Remesita.Sdk.Http;
using Remesita.Sdk.Models;

namespace Remesita.Sdk.Resources;

/// <summary>
/// Direct payment capture, quotation, and reusable payer 2FA authorization flow.
/// </summary>
public sealed class PaymentAuthResource
{
    private readonly RemesitaHttpClient _http;

    internal PaymentAuthResource(RemesitaHttpClient http)
    {
        _http = http;
    }

    /// <summary>
    /// Calls <c>POST /rest/v1/payment/initiate</c> and normalizes <c>FeeAssumedBy</c>
    /// from <c>feeAssumedBy ?? feeAassumedBy</c>.
    /// </summary>
    public async Task<PaymentInitiateResult> InitiateAsync(
        string businessUnitId,
        string concept,
        string account,
        decimal? amount = null,
        string? feeAssumedBy = null,
        string? paymentAuthorizationToken = null,
        string? customId = null,
        string? ipnUrl = null,
        string? intent = null,
        IEnumerable<DistributionItem>? distribution = null,
        SubscriptionConfig? subscription = null,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject
        {
            ["businessUnitId"] = businessUnitId,
            ["concept"] = concept,
            ["account"] = account,
        };
        if (amount is not null) body["amount"] = amount.Value;
        if (feeAssumedBy is not null) body["feeAssumedBy"] = feeAssumedBy;
        if (paymentAuthorizationToken is not null) body["paymentAuthorizationToken"] = paymentAuthorizationToken;
        if (customId is not null) body["customId"] = customId;
        if (ipnUrl is not null) body["ipnUrl"] = ipnUrl;
        if (intent is not null) body["intent"] = intent;
        if (distribution is not null) body["distribution"] = JsonSerializer.SerializeToNode(distribution);
        if (subscription is not null) body["subscription"] = JsonSerializer.SerializeToNode(subscription);

        var res = await _http.RequestAsync(HttpMethod.Post, "/rest/v1/payment/initiate", body: body, cancellationToken: cancellationToken).ConfigureAwait(false);
        return PaymentInitiateResult.FromJson(AsObject(res));
    }

    public async Task<JsonObject> InitAuthorizationAsync(
        string businessUnitId,
        string account,
        string? feeAssumedBy = null,
        IEnumerable<DistributionItem>? distribution = null,
        SubscriptionConfig? subscription = null,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject
        {
            ["businessUnitId"] = businessUnitId,
            ["account"] = account,
        };
        if (feeAssumedBy is not null) body["feeAssumedBy"] = feeAssumedBy;
        if (distribution is not null) body["distribution"] = JsonSerializer.SerializeToNode(distribution);
        if (subscription is not null) body["subscription"] = JsonSerializer.SerializeToNode(subscription);

        var res = await _http.RequestAsync(HttpMethod.Post, "/rest/v1/payment/authorization/init", body: body, cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> RequestCodeAsync(
        string paymentSession,
        string channel,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject
        {
            ["paymentSession"] = paymentSession,
            ["channel"] = channel,
        };
        var res = await _http.RequestAsync(HttpMethod.Post, "/rest/v1/payment/authorization/request", body: body, cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    public async Task<JsonObject> ValidateCodeAsync(
        string paymentSession,
        string paymentAuthorizationToken,
        string code,
        string? recipientAccount = null,
        CancellationToken cancellationToken = default)
    {
        var body = new JsonObject
        {
            ["paymentSession"] = paymentSession,
            ["paymentAuthorizationToken"] = paymentAuthorizationToken,
            ["code"] = code,
        };
        if (recipientAccount is not null) body["recipientAccount"] = recipientAccount;

        var res = await _http.RequestAsync(HttpMethod.Post, "/rest/v1/payment/authorization/validate", body: body, cancellationToken: cancellationToken).ConfigureAwait(false);
        return AsObject(res);
    }

    private static JsonObject AsObject(JsonNode? node) =>
        node as JsonObject ?? new JsonObject { ["data"] = node?.DeepClone() };
}
