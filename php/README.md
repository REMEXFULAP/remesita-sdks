# Remesita PHP SDK (`remexfulap/remesita-sdk`)

Official zero-runtime-dependency PHP SDK (>= 7.4, `ext-curl`, `ext-json`) for the Remesita REST API.

## Installation

```bash
composer require remexfulap/remesita-sdk
```

## Quick Start

```php
<?php

use Remesita\RemesitaClient;

$client = new RemesitaClient([
    'apiKey' => getenv('REMESITA_API_KEY'),
    'apiSecret' => getenv('REMESITA_API_SECRET'),
]);

// Lazily authenticates on first request and refreshes automatically once on HTTP 401
$profile = $client->account->me();
$balance = $client->account->balance();
```

### Configuration Options

- `baseUrl` (`string`, default `https://api.remesita.com`, trailing slash stripped)
- `apiKey` (`?string`) & `apiSecret` (`?string`) for lazy auth & 401 refresh
- `accessToken` (`?string`) pre-issued token (any leading `Bearer ` prefix is normalized automatically)
- `timeout` (`float`, default `30.0` seconds)
- `maxRetries` (`int`, default `2`) for bounded HTTP `429` retries honoring `Retry-After`
- `transport` (`HttpTransportInterface`) & `sleeper` (`SleeperInterface`) for custom HTTP / deterministic testing

## Resources (24 Operations)

- **`$client->auth`**: `authenticate(?string $apiKey = null, ?string $apiSecret = null)`
- **`$client->account`**: `me()`, `updateProfile(array $payload)`, `listBusinesses()`, `lookupCode(string $code)`, `balance()`, `limits(?string $locale = null)`
- **`$client->paymentLinks`**: `create(array $payload)`, `list(string $businessUnitIdOrWallet, int $pg = 1, int $pgSize = 25)`, `delete(string $businessUnitId, string $id)`
- **`$client->paymentAuth`**: `initiate(array $payload)` (normalizes `feeAssumedBy` from `feeAassumedBy`), `initAuthorization(array $payload)`, `requestCode(array $payload)`, `validateCode(array $payload)`
- **`$client->orders`**: `create(array $payload)`, `get(string $reference)`, `budget(array $payload)`, `listP2p(array $query = [])`, `deliveryZones(string $iso2, array $query = [])`
- **`$client->wallet`**: `get()`, `transactions(int $pg = 1, int $pgSize = 25, array $filters = [])`, `exportTransactions(array $payload = [])`, `transfer(string $uid, array $payload, array $totpHeaders = [])`, `cancelTransfer(string $tid)`

### Split Calculation Helper

```php
$merchantNet = RemesitaClient::calculateMerchantAmount(100.0, [
    ['account' => 'partner_1', 'fixed_amount' => 10],
    ['account' => 'partner_2', 'percentage_amount' => 25],
]); // 65.0
```

## Error Handling

All HTTP errors and soft-200 (`success: false`) envelopes throw typed exceptions extending `Remesita\Exceptions\RemesitaException`:

- `ValidationException` (`400`, `422`)
- `AuthenticationException` (`401`)
- `PermissionException` (`403`) and `KycRequiredException` (`code === 'KYC_REQUIRED'`, extends `PermissionException`)
- `NotFoundException` (`404`)
- `RateLimitException` (`429`, exposes `getRetryAfter()`)
- `TotpRequiredException` (`511`)

## Webhooks

```php
use Remesita\Webhooks\WebhookVerifier;

$isValid = WebhookVerifier::verifySignature(
    $rawBody,
    $_SERVER['HTTP_X_REMESITA_SIGNATURE'] ?? '',
    getenv('REMESITA_WEBHOOK_SECRET')
);

// Supports both timestamped (`t=<ts>,v1=<hex>`) and raw hex signatures:
$header = WebhookVerifier::signPayload($rawBody, $secret, time());
$rawHex = WebhookVerifier::signPayload($rawBody, $secret);
```

## Testing

```bash
find src tests -name '*.php' -exec php -l {} +
php tests/run.php
```
