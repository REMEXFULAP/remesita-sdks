<p>
  <a href="../README.md">← All SDKs</a> · <strong>🇺🇸 English</strong> · 🇪🇸 <a href="./README.es.md">Español</a>
</p>

# Remesita Dart / Flutter SDK (`remesita_sdk`)

![Dart](https://img.shields.io/badge/Dart-%3E%3D%203.2-0175C2?style=flat-square)
![Dependencies](https://img.shields.io/badge/Runtime%20Dependencies-Zero%20(stdlib%20only)-29E3B5?style=flat-square)

Official zero-dependency Dart SDK (`Dart >= 3.2`, server-side Dart or backend services) for the Remesita REST API.

> [!CAUTION]
> Never embed `apiKey` or `apiSecret` inside client-side Flutter mobile/web app binaries. Use this SDK from a secure Dart backend (Shelf / Dart Frog / Serverpod) or server-side workers.

---

## Installation

Add the Git dependency in your `pubspec.yaml`:

```yaml
dependencies:
  remesita_sdk:
    git:
      url: https://github.com/REMEXFULAP/remesita-sdks.git
      path: dart
      ref: main
```

---

## Configuration

```dart
import 'dart:io';
import 'package:remesita_sdk/remesita_sdk.dart';

final client = RemesitaClient(
  apiKey: Platform.environment['REMESITA_API_KEY'],
  apiSecret: Platform.environment['REMESITA_API_SECRET'],
);
```

| Parameter | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `baseUrl` | `String` | `https://api.remesita.com` | API base URL (trailing slashes stripped automatically). |
| `apiKey` | `String?` | `null` | Business API key for lazy auth and automatic `401` refresh. |
| `apiSecret` | `String?` | `null` | Business API secret paired with `apiKey`. |
| `accessToken` | `String?` | `null` | Pre-issued JWT (`Bearer ` prefix normalized automatically). |
| `timeout` | `Duration` | `30s` | HTTP request timeout. |
| `maxRetries` | `int` | `2` | Bounded `429` retries honoring `Retry-After`. |
| `transport` | `HttpTransport?` | `dart:io` | Custom HTTP transport for mocks or frameworks. |
| `sleeper` | `Sleeper?` | `Future.delayed` | Custom backoff delay hook for tests. |

---

## Integration Recipes

### 1. Account, Balances & Limits

```dart
final profile = await client.account.getProfile();
final businesses = await client.account.listBusinesses();
final balance = await client.account.getBalance();
final limits = await client.account.getLimits(locale: 'en');
```

### 2. Hosted Checkout (Payment Links)

```dart
final link = await client.paymentLinks.create(
  concept: 'Order #1042',
  businessUnitId: 'bu_123',
  amount: 49.99,
  feeAssumedBy: 'payer',
  ipnUrl: 'https://merchant.example.com/webhooks/remesita',
  successUrl: 'https://merchant.example.com/checkout/success',
  cancelUrl: 'https://merchant.example.com/checkout/cancel',
);
print(link['link']);
```

### 3. Reusable 2-Step Payer Authorization

```dart
final init = await client.paymentAuth.initAuthorization(
  businessUnitId: 'bu_123',
  account: '+5351234567',
  feeAssumedBy: 'collector',
);

final req = await client.paymentAuth.requestCode(
  paymentSession: init['paymentSession'] as String,
  channel: 'whatsapp',
);

await client.paymentAuth.validateCode(
  paymentSession: init['paymentSession'] as String,
  paymentAuthorizationToken: req['paymentAuthorizationToken'] as String,
  code: '654321',
);

final charge = await client.paymentAuth.initiate(
  businessUnitId: 'bu_123',
  concept: 'Subscription Renewal',
  account: '+5351234567',
  amount: 25.0,
  paymentAuthorizationToken: req['paymentAuthorizationToken'] as String,
);
```

### 4. Orders, Budget Quotes & Delivery Zones

```dart
final quote = await client.orders.budget(
  sku: 'CASH_CUP',
  recipientAmount: 5000,
  recipientIso: 'CU',
);

final zones = await client.orders.getDeliveryZones('CU', currency: 'USD');

final order = await client.orders.create(
  businessUnitId: 'bu_123',
  sku: 'CASH_CUP',
  recipientAmount: 100.0,
  recipientAccount: '9200000000000000',
  recipientName: 'Ana Perez',
  recipientPhone: '+5351234567',
  reference: 'ORD202612180001',
);

final status = await client.orders.get('ORD202612180001');
```

### 5. Wallet Transfers with `511` TOTP Step-Up

```dart
try {
  await client.wallet.transfer('uid_target', amount: 25.0, memo: 'Partner payout');
} on TotpRequiredException {
  await client.wallet.transfer(
    'uid_target',
    amount: 25.0,
    memo: 'Partner payout',
    totpCode: '123456',
  );
}
```

### 6. Local Fee Calculation Helper

```dart
final calc = client.calculateMerchantAmount(
  desiredNetAmount: 100.0,
  fixFee: 1.0,
  percentFee: 0.05,
  feeAssumedBy: 'collector',
);
print(calc.chargeAmount); // 106.32
```

### 7. Webhook Verification & Error Handling

```dart
final isValid = WebhookVerifier.verifySignature(
  rawBody,
  signatureHeader,
  webhookSecret,
  toleranceSeconds: 300,
);
```

All HTTP errors and soft-200 `{ "success": false }` payloads throw typed subclasses of `RemesitaException`: `ValidationException`, `AuthenticationException`, `PermissionException`, `KycRequiredException` (`code == 'KYC_REQUIRED'`), `NotFoundException`, `ConflictException`, `RateLimitException`, `TotpRequiredException`, and `WebhookSignatureException`. Always call `client.close()` when shutting down.

---

## Complete API Reference (24 Operations)

See the [24-Endpoint Cross-SDK Matrix](../docs/en/endpoints-reference.md):

- **`client.auth`**: `authenticate()`
- **`client.account`**: `getProfile()`, `updateProfile()`, `listBusinesses()`, `lookupByCode()`, `getBalance()`, `getLimits()`
- **`client.paymentLinks`**: `create()`, `list()`, `delete()`
- **`client.paymentAuth`**: `initiate()`, `initAuthorization()`, `requestCode()`, `validateCode()`
- **`client.orders`**: `create()`, `get()`, `quote()` / `budget()`, `listP2p()`, `getDeliveryZones()`
- **`client.wallet`**: `getSummary()`, `listTransactions()`, `exportTransactions()`, `transfer()`, `cancelTransfer()`

---

## Running Tests

```bash
dart analyze
dart run test/remesita_sdk_test.dart
```
