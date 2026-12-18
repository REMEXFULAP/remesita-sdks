# Remesita Official Dart SDK (`remesita_sdk`)

Zero-dependency Dart SDK (>= 3.2.0) for the official Remesita REST API.

## Features

- All 24 public Remesita REST endpoints across `auth`, `account`, `paymentLinks`, `paymentAuth`, `orders`, and `wallet`
- Automatic `Bearer ` prefix normalization (`Bearer <token>` deduplication)
- Lazy authentication with `apiKey` + `apiSecret` and single automatic re-auth retry on HTTP `401`
- Bounded HTTP `429` retry honoring `Retry-After` with injectable transport & sleeper
- Typed exceptions (`ValidationException`, `AuthenticationException`, `PermissionException`, `KycRequiredException`, `NotFoundException`, `RateLimitException`, `TotpRequiredException`, `RemesitaException`) plus soft-200 `{ "success": false }` handling
- `paymentAuth.initiate` normalization of `feeAssumedBy` (`feeAssumedBy ?? feeAassumedBy`)
- Pure-Dart RFC 2104 HMAC-SHA256 `WebhookVerifier` (`signPayload`, `verifySignature`)
- Local `calculateMerchantAmount` fee calculator

## Quick Start

```dart
import 'package:remesita_sdk/remesita_sdk.dart';

Future<void> main() async {
  final client = RemesitaClient(
    apiKey: 'your_api_key',
    apiSecret: 'your_api_secret',
  );

  try {
    final profile = await client.account.getProfile();
    print(profile['name']);

    final link = await client.paymentLinks.create(
      businessUnitId: 'biz_123',
      amount: 25.0,
      concept: 'Order #1001',
      feeAssumedBy: 'collector',
    );
    print(link['link']);
  } finally {
    client.close();
  }
}
```

## Webhooks & Local Fee Calculation

```dart
final isValid = WebhookVerifier.verifySignature(
  rawBody,
  signatureHeader,
  webhookSecret,
  toleranceSeconds: 300,
);

final calc = calculateMerchantAmount(
  desiredNetAmount: 100.0,
  fixFee: 1.0,
  percentFee: 0.05,
  feeAssumedBy: 'collector',
);
print(calc.chargeAmount); // 106.32
```

## Running Tests

```bash
dart analyze
dart run test/remesita_sdk_test.dart
```
