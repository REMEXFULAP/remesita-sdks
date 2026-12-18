<p>
  <a href="../README.md">← All SDKs</a> · <strong>🇺🇸 English</strong> · 🇪🇸 <a href="./README.es.md">Español</a>
</p>

# Remesita PHP SDK (`remexfulap/remesita-sdk`)

![PHP](https://img.shields.io/badge/PHP-%3E%3D%207.4-777BB4?style=flat-square)
![Dependencies](https://img.shields.io/badge/Runtime%20Dependencies-Zero%20(ext--curl%2C%20ext--json)-29E3B5?style=flat-square)

Official zero-runtime-dependency PHP SDK for the Remesita REST API supporting `PHP >= 7.4` through `PHP 8.3+`.

---

## Installation

### From GitHub Monorepo (Composer VCS / Subtree / Local Path)

Add the monorepo to your `composer.json` or require via local path if vendored:

```json
{
  "repositories": [
    {
      "type": "path",
      "url": "./path/to/remesita-sdks/php"
    }
  ],
  "require": {
    "remexfulap/remesita-sdk": "*"
  }
}
```

Or install via Packagist once published:

```bash
composer require remexfulap/remesita-sdk
```

---

## Configuration

```php
<?php

use Remesita\RemesitaClient;

$client = new RemesitaClient([
    'apiKey' => getenv('REMESITA_API_KEY'),
    'apiSecret' => getenv('REMESITA_API_SECRET'),
]);
```

| Option | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `baseUrl` | `string` | `https://api.remesita.com` | API origin (trailing slashes normalized automatically). |
| `apiKey` | `?string` | `null` | Business API key for lazy auth and automatic `401` refresh. |
| `apiSecret` | `?string` | `null` | Business API secret paired with `apiKey`. |
| `accessToken` | `?string` | `null` | Pre-issued Bearer token (`Bearer ` prefix deduplicated automatically). |
| `timeout` | `float` | `30.0` | Request timeout in seconds. |
| `maxRetries` | `int` | `2` | Bounded automatic retries on HTTP `429` honoring `Retry-After`. |
| `transport` | `?HttpTransportInterface` | `CurlTransport` | Custom transport for frameworks or deterministic tests. |
| `sleeper` | `?SleeperInterface` | `SystemSleeper` | Custom backoff sleeper for tests. |

---

## Integration Recipes

### 1. Account, Balances & Limits

```php
$profile = $client->account->me();
$businesses = $client->account->listBusinesses();
$balance = $client->account->balance();
$limits = $client->account->limits('en');
```

### 2. Hosted Checkout (Payment Links)

```php
$link = $client->paymentLinks->create([
    'businessUnitId' => 'bu_123',
    'amount' => 49.99,
    'concept' => 'Order #1042',
    'feeAssumedBy' => 'payer',
    'ipnUrl' => 'https://merchant.example.com/webhooks/remesita',
    'successUrl' => 'https://merchant.example.com/checkout/success',
    'cancelUrl' => 'https://merchant.example.com/checkout/cancel',
]);

header('Location: ' . $link['link']);
```

### 3. Reusable 2-Step Payer Authorization

```php
$init = $client->paymentAuth->initAuthorization([
    'businessUnitId' => 'bu_123',
    'account' => '+5351234567',
    'feeAssumedBy' => 'collector',
]);

$req = $client->paymentAuth->requestCode([
    'paymentSession' => $init['paymentSession'],
    'channel' => 'whatsapp',
]);

$client->paymentAuth->validateCode([
    'paymentSession' => $init['paymentSession'],
    'paymentAuthorizationToken' => $req['paymentAuthorizationToken'],
    'code' => '654321',
]);

$charge = $client->paymentAuth->initiate([
    'businessUnitId' => 'bu_123',
    'account' => '+5351234567',
    'amount' => 25.00,
    'concept' => 'Subscription Renewal',
    'paymentAuthorizationToken' => $req['paymentAuthorizationToken'],
]);
```

### 4. Orders, Budget Quotes & Delivery Zones

```php
$quote = $client->orders->budget([
    'sku' => 'CASH_CUP',
    'recipientAmount' => 5000,
    'recipientIso' => 'CU',
]);

$zones = $client->orders->deliveryZones('CU', ['currency' => 'USD']);

$order = $client->orders->create([
    'businessUnitId' => 'bu_123',
    'sku' => 'CASH_CUP',
    'recipientAmount' => 100.00,
    'recipientAccount' => '9200000000000000',
    'recipientName' => 'Ana Perez',
    'recipientPhone' => '+5351234567',
    'reference' => 'ORD202612180001',
]);

$status = $client->orders->get('ORD202612180001');
```

### 5. Wallet Transfers with `511` TOTP Step-Up

```php
use Remesita\Exceptions\TotpRequiredException;

try {
    $client->wallet->transfer('uid_target', [
        'amount' => 25.00,
        'memo' => 'Partner payout',
    ]);
} catch (TotpRequiredException $e) {
    $result = $client->wallet->transfer(
        'uid_target',
        ['amount' => 25.00, 'memo' => 'Partner payout'],
        ['x-totp-code' => '123456']
    );
}
```

### 6. Split Calculation Helper

```php
$merchantNet = RemesitaClient::calculateMerchantAmount(100.0, [
    ['account' => 'partner_1', 'fixed_amount' => 10],
    ['account' => 'partner_2', 'percentage_amount' => 25],
]); // 65.0
```

### 7. Webhook Verification & Error Handling

```php
use Remesita\Exceptions\AuthenticationException;
use Remesita\Exceptions\KycRequiredException;
use Remesita\Exceptions\RateLimitException;
use Remesita\Exceptions\ValidationException;
use Remesita\Exceptions\WebhookSignatureException;
use Remesita\Webhooks\WebhookVerifier;

try {
    $event = WebhookVerifier::constructEvent(
        file_get_contents('php://input'),
        $_SERVER['HTTP_X_REMESITA_SIGNATURE'] ?? '',
        getenv('REMESITA_WEBHOOK_SECRET'),
        300
    );
} catch (WebhookSignatureException $e) {
    http_response_code(400);
    exit('Invalid signature');
}
```

All API errors throw subclasses of `Remesita\Exceptions\RemesitaException`: `ValidationException` (`400/422`), `AuthenticationException` (`401`), `PermissionException` (`403`), `KycRequiredException` (`403 KYC_REQUIRED`), `NotFoundException` (`404`), `ConflictException` (`409`), `RateLimitException` (`429`), and `TotpRequiredException` (`511`).

---

## Complete API Reference (24 Operations)

See the [24-Endpoint Cross-SDK Matrix](../docs/en/endpoints-reference.md) for parameter mappings across all languages:

- **`$client->auth`**: `authenticate(?string $apiKey = null, ?string $apiSecret = null)`
- **`$client->account`**: `me()`, `updateProfile(array $payload)`, `listBusinesses()`, `lookupCode(string $code)`, `balance()`, `limits(?string $locale = null)`
- **`$client->paymentLinks`**: `create(array $payload)`, `list(string $businessUnitIdOrWallet, int $pg = 1, int $pgSize = 25)`, `delete(string $businessUnitId, string $id)`
- **`$client->paymentAuth`**: `initiate(array $payload)`, `initAuthorization(array $payload)`, `requestCode(array $payload)`, `validateCode(array $payload)`
- **`$client->orders`**: `create(array $payload)`, `get(string $reference)`, `budget(array $payload)`, `listP2p(array $query = [])`, `deliveryZones(string $iso2, array $query = [])`
- **`$client->wallet`**: `get()`, `transactions(int $pg = 1, int $pgSize = 25, array $filters = [])`, `exportTransactions(array $payload = [])`, `transfer(string $uid, array $payload, array $totpHeaders = [])`, `cancelTransfer(string $tid)`

---

## Testing

```bash
find src tests -name '*.php' -exec php -l {} +
php tests/run.php
```
