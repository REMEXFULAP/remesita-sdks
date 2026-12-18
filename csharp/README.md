# Remesita Official C# / .NET SDK (`Remesita.Sdk`)

Zero-dependency .NET 8 SDK (`net8.0`, nullable enabled) for the official Remesita REST API.

## Features

- All 24 public Remesita REST endpoints across `Auth`, `Account`, `PaymentLinks`, `PaymentAuth`, `Orders`, and `Wallet`
- Automatic `Bearer ` prefix normalization (`Bearer <token>` deduplication)
- Lazy authentication with `ApiKey` + `ApiSecret` and single automatic re-auth retry on HTTP `401`
- Bounded HTTP `429` retry honoring `Retry-After` with injectable `HttpMessageHandler` & `Sleeper`
- Typed exception hierarchy (`ValidationException`, `AuthenticationException`, `PermissionException`, `KycRequiredException`, `NotFoundException`, `RateLimitException`, `TotpRequiredException`, `RemesitaException`) plus soft-200 `{ "success": false }` handling
- `PaymentAuth.InitiateAsync` normalization of `FeeAssumedBy` (`feeAssumedBy ?? feeAassumedBy`)
- HMAC-SHA256 `WebhookVerifier` (`SignPayload`, `VerifySignature`) with constant-time comparison
- Local `RemesitaClient.CalculateMerchantAmount` fee calculator

## Quick Start

```csharp
using Remesita.Sdk;

using var client = new RemesitaClient(
    apiKey: "your_api_key",
    apiSecret: "your_api_secret");

var profile = await client.Account.GetProfileAsync();
Console.WriteLine(profile["name"]);

var link = await client.PaymentLinks.CreateAsync(
    concept: "Order #1001",
    businessUnitId: "biz_123",
    amount: 25.00m,
    feeAssumedBy: "collector");
Console.WriteLine(link["link"]);
```

## Webhooks & Local Fee Calculation

```csharp
using Remesita.Sdk;
using Remesita.Sdk.Webhooks;

var isValid = WebhookVerifier.VerifySignature(
    rawBody,
    signatureHeader,
    webhookSecret,
    toleranceSeconds: 300);

var calc = RemesitaClient.CalculateMerchantAmount(
    desiredNetAmount: 100m,
    fixFee: 1m,
    percentFee: 0.05m,
    feeAssumedBy: "collector");
Console.WriteLine(calc.ChargeAmount); // 106.32
```

## Running Tests

```bash
dotnet test --configuration Release
```
