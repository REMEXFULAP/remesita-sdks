<p>
  <a href="../README.md">← All SDKs</a> · <strong>🇺🇸 English</strong> · 🇪🇸 <a href="./README.es.md">Español</a>
</p>

# Remesita C# / .NET SDK (`Remesita.Sdk`)

![.NET](https://img.shields.io/badge/.NET-8.0-512BD4?style=flat-square)
![Dependencies](https://img.shields.io/badge/Runtime%20Dependencies-Zero%20(BCL%20only)-29E3B5?style=flat-square)

Official zero-dependency .NET 8 SDK (`net8.0`, nullable enabled) for the Remesita REST API.

---

## Installation

Reference the SDK project directly from a clone or submodule of the monorepo:

```xml
<ItemGroup>
  <ProjectReference Include="..\remesita-sdks\csharp\src\Remesita.Sdk\Remesita.Sdk.csproj" />
</ItemGroup>
```

Or via `dotnet`:

```bash
dotnet add reference ./path/to/remesita-sdks/csharp/src/Remesita.Sdk/Remesita.Sdk.csproj
```

---

## Configuration

```csharp
using Remesita.Sdk;

using var client = new RemesitaClient(
    apiKey: Environment.GetEnvironmentVariable("REMESITA_API_KEY"),
    apiSecret: Environment.GetEnvironmentVariable("REMESITA_API_SECRET"));
```

| Parameter | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `baseUrl` | `string` | `https://api.remesita.com` | API base URL (trailing slashes normalized automatically). |
| `apiKey` | `string?` | `null` | Business API key for lazy auth and automatic `401` refresh. |
| `apiSecret` | `string?` | `null` | Business API secret paired with `apiKey`. |
| `accessToken` | `string?` | `null` | Pre-issued Bearer token (`Bearer ` prefix normalized automatically). |
| `timeout` | `TimeSpan?` | `30s` | Request timeout duration. |
| `maxRetries` | `int` | `2` | Bounded HTTP `429` retries honoring `Retry-After`. |
| `httpMessageHandler` | `HttpMessageHandler?` | default | Injectable HTTP handler for ASP.NET Core / tests. |

---

## Integration Recipes

### 1. Account, Balances & Limits

```csharp
var profile = await client.Account.GetProfileAsync();
var businesses = await client.Account.ListBusinessesAsync();
var balance = await client.Account.GetBalanceAsync();
var limits = await client.Account.GetLimitsAsync(locale: "en");
```

### 2. Hosted Checkout (Payment Links)

```csharp
var link = await client.PaymentLinks.CreateAsync(
    concept: "Order #1042",
    businessUnitId: "bu_123",
    amount: 49.99m,
    feeAssumedBy: "payer",
    ipnUrl: "https://merchant.example.com/webhooks/remesita",
    successUrl: "https://merchant.example.com/checkout/success",
    cancelUrl: "https://merchant.example.com/checkout/cancel");

Console.WriteLine(link["link"]);
```

### 3. Reusable 2-Step Payer Authorization

```csharp
var init = await client.PaymentAuth.InitAuthorizationAsync(
    businessUnitId: "bu_123",
    account: "+5351234567",
    feeAssumedBy: "collector");

var req = await client.PaymentAuth.RequestCodeAsync(
    paymentSession: init["paymentSession"]!.GetValue<string>(),
    channel: "whatsapp");

await client.PaymentAuth.ValidateCodeAsync(
    paymentSession: init["paymentSession"]!.GetValue<string>(),
    paymentAuthorizationToken: req["paymentAuthorizationToken"]!.GetValue<string>(),
    code: "654321");

var charge = await client.PaymentAuth.InitiateAsync(
    businessUnitId: "bu_123",
    concept: "Subscription Renewal",
    account: "+5351234567",
    amount: 25.00m,
    paymentAuthorizationToken: req["paymentAuthorizationToken"]!.GetValue<string>());
```

### 4. Orders, Budget Quotes & Delivery Zones

```csharp
var quote = await client.Orders.BudgetAsync(
    sku: "CASH_CUP",
    recipientAmount: 5000m,
    recipientIso: "CU");

var zones = await client.Orders.GetDeliveryZonesAsync("CU", currency: "USD");

var order = await client.Orders.CreateAsync(
    businessUnitId: "bu_123",
    sku: "CASH_CUP",
    recipientAmount: 100.00m,
    recipientAccount: "9200000000000000",
    recipientName: "Ana Perez",
    recipientPhone: "+5351234567",
    reference: "ORD202612180001");

var status = await client.Orders.GetAsync("ORD202612180001");
```

### 5. Wallet Transfers with `511` TOTP Step-Up

```csharp
using Remesita.Sdk.Exceptions;

try
{
    await client.Wallet.TransferAsync("uid_target", 25.00m, memo: "Partner payout");
}
catch (TotpRequiredException)
{
    await client.Wallet.TransferAsync(
        "uid_target",
        25.00m,
        memo: "Partner payout",
        totpCode: "123456");
}
```

### 6. Local Fee Calculation Helper

```csharp
var calc = RemesitaClient.CalculateMerchantAmount(
    desiredNetAmount: 100m,
    fixFee: 1m,
    percentFee: 0.05m,
    feeAssumedBy: "collector");
Console.WriteLine(calc.ChargeAmount); // 106.32
```

### 7. Webhook Verification & Typed Exceptions

```csharp
using Remesita.Sdk.Webhooks;

bool isValid = WebhookVerifier.VerifySignature(
    rawBody,
    signatureHeader,
    Environment.GetEnvironmentVariable("REMESITA_WEBHOOK_SECRET")!,
    toleranceSeconds: 300);
```

All HTTP errors and soft-200 `{ "success": false }` envelopes throw typed subclasses of `RemesitaException`: `ValidationException` (`400/422`), `AuthenticationException` (`401`), `PermissionException` (`403`), `KycRequiredException` (`403 KYC_REQUIRED`), `NotFoundException` (`404`), `ConflictException` (`409`), `RateLimitException` (`429`), `TotpRequiredException` (`511`), and `WebhookSignatureException`.

---

## Complete API Reference (24 Operations)

See the [24-Endpoint Cross-SDK Matrix](../docs/en/endpoints-reference.md):

- **`client.Auth`**: `AuthenticateAsync`
- **`client.Account`**: `GetProfileAsync`, `UpdateProfileAsync`, `ListBusinessesAsync`, `LookupByCodeAsync`, `GetBalanceAsync`, `GetLimitsAsync`
- **`client.PaymentLinks`**: `CreateAsync`, `ListAsync`, `DeleteAsync`
- **`client.PaymentAuth`**: `InitiateAsync`, `InitAuthorizationAsync`, `RequestCodeAsync`, `ValidateCodeAsync`
- **`client.Orders`**: `CreateAsync`, `GetAsync`, `QuoteAsync` / `BudgetAsync`, `ListP2pAsync`, `GetDeliveryZonesAsync`
- **`client.Wallet`**: `GetSummaryAsync`, `ListTransactionsAsync`, `ExportTransactionsAsync`, `TransferAsync`, `CancelTransferAsync`

---

## Running Tests

```bash
dotnet test --configuration Release
```
