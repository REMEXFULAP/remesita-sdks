using System.Text.Json.Nodes;
using System.Text.Json.Serialization;

namespace Remesita.Sdk.Models;

/// <summary>
/// Distribution split item used in payment authorization and initiate requests.
/// </summary>
public sealed class DistributionItem
{
    [JsonPropertyName("account")]
    public string Account { get; set; } = string.Empty;

    [JsonPropertyName("fixed_amount")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public decimal? FixedAmount { get; set; }

    [JsonPropertyName("percentage_amount")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public decimal? PercentageAmount { get; set; }
}

/// <summary>
/// Recurring subscription configuration for payment authorization / capture.
/// </summary>
public sealed class SubscriptionConfig
{
    [JsonPropertyName("id")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public int? Id { get; set; }

    [JsonPropertyName("amount")]
    public decimal Amount { get; set; }

    [JsonPropertyName("frequency")]
    public string Frequency { get; set; } = "monthly";

    [JsonPropertyName("times")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public int? Times { get; set; }

    [JsonPropertyName("start")]
    public string Start { get; set; } = string.Empty;

    [JsonPropertyName("end")]
    public string End { get; set; } = string.Empty;
}

/// <summary>
/// Response returned from <c>POST /rest/v1/auth</c>.
/// </summary>
public sealed class AuthResult
{
    public string AccessToken { get; init; } = string.Empty;
    public JsonObject? User { get; init; }
    public JsonObject Raw { get; init; } = new();

    public static AuthResult FromJson(JsonObject json)
    {
        var token = json["accessToken"]?.ToString() ?? string.Empty;
        var user = json["user"] as JsonObject;
        return new AuthResult
        {
            AccessToken = token,
            User = user,
            Raw = json,
        };
    }
}

/// <summary>
/// Response returned from <c>POST /rest/v1/payment/initiate</c>, normalizing
/// <c>feeAssumedBy</c> from <c>feeAssumedBy ?? feeAassumedBy</c>.
/// </summary>
public sealed class PaymentInitiateResult
{
    public string? Status { get; init; }
    public string? Order { get; init; }
    public string? PaymentAuthorizationToken { get; init; }
    public string? FeeAssumedBy { get; init; }
    public decimal? Fee { get; init; }
    public decimal? TotalAmount { get; init; }
    public string? PaymentSession { get; init; }
    public JsonArray? Options { get; init; }
    public JsonObject Raw { get; init; } = new();

    public static PaymentInitiateResult FromJson(JsonObject json)
    {
        var cloned = json.DeepClone() as JsonObject ?? new JsonObject();
        var normalizedFeeAssumedBy = (cloned["feeAssumedBy"] ?? cloned["feeAassumedBy"])?.ToString();
        if (normalizedFeeAssumedBy is not null)
        {
            cloned["feeAssumedBy"] = normalizedFeeAssumedBy;
        }

        return new PaymentInitiateResult
        {
            Status = cloned["status"]?.ToString(),
            Order = cloned["order"]?.ToString(),
            PaymentAuthorizationToken = cloned["paymentAuthorizationToken"]?.ToString(),
            FeeAssumedBy = normalizedFeeAssumedBy,
            Fee = TryReadDecimal(cloned["fee"]),
            TotalAmount = TryReadDecimal(cloned["totalAmount"]),
            PaymentSession = cloned["paymentSession"]?.ToString(),
            Options = cloned["options"] as JsonArray,
            Raw = cloned,
        };
    }

    private static decimal? TryReadDecimal(JsonNode? node)
    {
        if (node is null) return null;
        if (node is JsonValue v)
        {
            if (v.TryGetValue<decimal>(out var d)) return d;
            if (v.TryGetValue<double>(out var dbl)) return (decimal)dbl;
        }
        return decimal.TryParse(node.ToString(), out var parsed) ? parsed : null;
    }
}

/// <summary>
/// Result of a local merchant fee and gross/net calculation.
/// </summary>
public sealed class MerchantAmountCalculation
{
    public decimal ChargeAmount { get; init; }
    public decimal NetAmount { get; init; }
    public decimal PayerTotal { get; init; }
    public decimal Fee { get; init; }
    public decimal FixFee { get; init; }
    public decimal PercentFee { get; init; }
    public string FeeAssumedBy { get; init; } = "collector";
}
