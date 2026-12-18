<p>
  <a href="../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="./README.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# SDK Oficial de Remesita para C# / .NET (`Remesita.Sdk`)

![.NET](https://img.shields.io/badge/.NET-8.0-512BD4?style=flat-square)
![Dependencias](https://img.shields.io/badge/Dependencias%20de%20Runtime-Cero%20(solo%20BCL)-29E3B5?style=flat-square)

SDK oficial sin dependencias externas para .NET 8 (`net8.0`, nullable habilitado) orientado a la API REST de Remesita.

---

## Instalación

Referencia el proyecto directamente desde un clon o submódulo del monorepo:

```xml
<ItemGroup>
  <ProjectReference Include="..\remesita-sdks\csharp\src\Remesita.Sdk\Remesita.Sdk.csproj" />
</ItemGroup>
```

O mediante CLI de `dotnet`:

```bash
dotnet add reference ./ruta/a/remesita-sdks/csharp/src/Remesita.Sdk/Remesita.Sdk.csproj
```

---

## Configuración

```csharp
using Remesita.Sdk;

using var client = new RemesitaClient(
    apiKey: Environment.GetEnvironmentVariable("REMESITA_API_KEY"),
    apiSecret: Environment.GetEnvironmentVariable("REMESITA_API_SECRET"));
```

| Parámetro | Tipo | Valor por Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `baseUrl` | `string` | `https://api.remesita.com` | URL base de la API (normaliza barras finales). |
| `apiKey` | `string?` | `null` | Clave API para auth perezosa y renovación ante `401`. |
| `apiSecret` | `string?` | `null` | Secreto API asociado a `apiKey`. |
| `accessToken` | `string?` | `null` | Token JWT preemitido (limpia prefijos `Bearer ` duplicados). |
| `timeout` | `TimeSpan?` | `30s` | Tiempo máximo de espera por petición. |
| `maxRetries` | `int` | `2` | Reintentos acotados ante HTTP `429` respetando `Retry-After`. |
| `httpMessageHandler` | `HttpMessageHandler?` | por defecto | Handler HTTP inyectable para pruebas o ASP.NET Core. |

---

## Ejemplos de Integración

### 1. Cuenta, Saldos y Límites

```csharp
var profile = await client.Account.GetProfileAsync();
var businesses = await client.Account.ListBusinessesAsync();
var balance = await client.Account.GetBalanceAsync();
var limits = await client.Account.GetLimitsAsync(locale: "es");
```

### 2. Checkout Alojado (Enlaces de Pago)

```csharp
var link = await client.PaymentLinks.CreateAsync(
    concept: "Orden #1042",
    businessUnitId: "bu_123",
    amount: 49.99m,
    feeAssumedBy: "payer",
    ipnUrl: "https://comercio.ejemplo.com/webhooks/remesita",
    successUrl: "https://comercio.ejemplo.com/checkout/exito",
    cancelUrl: "https://comercio.ejemplo.com/checkout/cancelado");

Console.WriteLine(link["link"]);
```

### 3. Autorización Reutilizable en 2 Pasos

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
    concept: "Renovación de suscripción",
    account: "+5351234567",
    amount: 25.00m,
    paymentAuthorizationToken: req["paymentAuthorizationToken"]!.GetValue<string>());
```

### 4. Órdenes, Presupuestos y Zonas de Entrega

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
    recipientName: "Ana Pérez",
    recipientPhone: "+5351234567",
    reference: "ORD202612180001");

var status = await client.Orders.GetAsync("ORD202612180001");
```

### 5. Transferencias Wallet con Verificación TOTP (`511`)

```csharp
using Remesita.Sdk.Exceptions;

try
{
    await client.Wallet.TransferAsync("uid_destino", 25.00m, memo: "Pago asociado");
}
catch (TotpRequiredException)
{
    await client.Wallet.TransferAsync(
        "uid_destino",
        25.00m,
        memo: "Pago asociado",
        totpCode: "123456");
}
```

### 6. Cálculo Local de Comisiones

```csharp
var calc = RemesitaClient.CalculateMerchantAmount(
    desiredNetAmount: 100m,
    fixFee: 1m,
    percentFee: 0.05m,
    feeAssumedBy: "collector");
Console.WriteLine(calc.ChargeAmount); // 106.32
```

### 7. Verificación de Webhooks y Excepciones Tipadas

```csharp
using Remesita.Sdk.Webhooks;

bool isValid = WebhookVerifier.VerifySignature(
    rawBody,
    signatureHeader,
    Environment.GetEnvironmentVariable("REMESITA_WEBHOOK_SECRET")!,
    toleranceSeconds: 300);
```

Todos los errores HTTP y respuestas `{ "success": false }` lanzan subclases de `RemesitaException`: `ValidationException` (`400/422`), `AuthenticationException` (`401`), `PermissionException` (`403`), `KycRequiredException` (`403 KYC_REQUIRED`), `NotFoundException` (`404`), `ConflictException` (`409`), `RateLimitException` (`429`), `TotpRequiredException` (`511`) y `WebhookSignatureException`.

---

## Cobertura Completa (24 Operaciones)

Consulta la [Matriz de Referencia por Lenguaje](../docs/es/referencia-endpoints.md):

- **`client.Auth`**: `AuthenticateAsync`
- **`client.Account`**: `GetProfileAsync`, `UpdateProfileAsync`, `ListBusinessesAsync`, `LookupByCodeAsync`, `GetBalanceAsync`, `GetLimitsAsync`
- **`client.PaymentLinks`**: `CreateAsync`, `ListAsync`, `DeleteAsync`
- **`client.PaymentAuth`**: `InitiateAsync`, `InitAuthorizationAsync`, `RequestCodeAsync`, `ValidateCodeAsync`
- **`client.Orders`**: `CreateAsync`, `GetAsync`, `QuoteAsync` / `BudgetAsync`, `ListP2pAsync`, `GetDeliveryZonesAsync`
- **`client.Wallet`**: `GetSummaryAsync`, `ListTransactionsAsync`, `ExportTransactionsAsync`, `TransferAsync`, `CancelTransferAsync`

---

## Pruebas

```bash
dotnet test --configuration Release
```
