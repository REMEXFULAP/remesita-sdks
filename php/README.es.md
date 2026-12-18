<p>
  <a href="../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="./README.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# SDK Oficial de Remesita para PHP (`remexfulap/remesita-sdk`)

![PHP](https://img.shields.io/badge/PHP-%3E%3D%207.4-777BB4?style=flat-square)
![Dependencias](https://img.shields.io/badge/Dependencias%20de%20Runtime-Cero%20(ext--curl%2C%20ext--json)-29E3B5?style=flat-square)

SDK oficial sin dependencias externas para la API REST de Remesita, compatible desde `PHP >= 7.4` hasta `PHP 8.3+`.

---

## Instalación

### Desde el Monorepo en GitHub (Ruta local / VCS en Composer)

Agrega la ruta al repositorio en tu `composer.json`:

```json
{
  "repositories": [
    {
      "type": "path",
      "url": "./ruta/a/remesita-sdks/php"
    }
  ],
  "require": {
    "remexfulap/remesita-sdk": "*"
  }
}
```

O mediante Packagist una vez publicado:

```bash
composer require remexfulap/remesita-sdk
```

---

## Configuración

```php
<?php

use Remesita\RemesitaClient;

$client = new RemesitaClient([
    'apiKey' => getenv('REMESITA_API_KEY'),
    'apiSecret' => getenv('REMESITA_API_SECRET'),
]);
```

| Opción | Tipo | Valor por Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `baseUrl` | `string` | `https://api.remesita.com` | Origen de la API (normaliza barras finales automáticamente). |
| `apiKey` | `?string` | `null` | Clave de API de negocio para auth perezosa y renovación automática ante `401`. |
| `apiSecret` | `?string` | `null` | Secreto de API asociado a `apiKey`. |
| `accessToken` | `?string` | `null` | Token Bearer preemitido (elimina prefijos `Bearer ` redundantes). |
| `timeout` | `float` | `30.0` | Tiempo límite por petición en segundos. |
| `maxRetries` | `int` | `2` | Reintentos acotados ante HTTP `429` respetando `Retry-After`. |
| `transport` | `?HttpTransportInterface` | `CurlTransport` | Transporte HTTP intercambiable para tests o clientes propios. |
| `sleeper` | `?SleeperInterface` | `SystemSleeper` | Temporizador de espera inyectable para pruebas deterministas. |

---

## Ejemplos de Integración

### 1. Cuenta, Saldos y Límites

```php
$profile = $client->account->me();
$businesses = $client->account->listBusinesses();
$balance = $client->account->balance();
$limits = $client->account->limits('es');
```

### 2. Checkout Alojado (Enlaces de Pago)

```php
$link = $client->paymentLinks->create([
    'businessUnitId' => 'bu_123',
    'amount' => 49.99,
    'concept' => 'Orden #1042',
    'feeAssumedBy' => 'payer',
    'ipnUrl' => 'https://comercio.ejemplo.com/webhooks/remesita',
    'successUrl' => 'https://comercio.ejemplo.com/checkout/exito',
    'cancelUrl' => 'https://comercio.ejemplo.com/checkout/cancelado',
]);

header('Location: ' . $link['link']);
```

### 3. Autorización Reutilizable en 2 Pasos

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
    'concept' => 'Renovación de suscripción',
    'paymentAuthorizationToken' => $req['paymentAuthorizationToken'],
]);
```

### 4. Órdenes, Cotizaciones y Zonas de Entrega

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
    'recipientName' => 'Ana Pérez',
    'recipientPhone' => '+5351234567',
    'reference' => 'ORD202612180001',
]);

$status = $client->orders->get('ORD202612180001');
```

### 5. Transferencias Wallet con Verificación TOTP (`511`)

```php
use Remesita\Exceptions\TotpRequiredException;

try {
    $client->wallet->transfer('uid_destino', [
        'amount' => 25.00,
        'memo' => 'Pago a comercio asociado',
    ]);
} catch (TotpRequiredException $e) {
    $result = $client->wallet->transfer(
        'uid_destino',
        ['amount' => 25.00, 'memo' => 'Pago a comercio asociado'],
        ['x-totp-code' => '123456']
    );
}
```

### 6. Cálculo Local de Repartos (Splits)

```php
$merchantNet = RemesitaClient::calculateMerchantAmount(100.0, [
    ['account' => 'partner_1', 'fixed_amount' => 10],
    ['account' => 'partner_2', 'percentage_amount' => 25],
]); // 65.0
```

### 7. Verificación de Webhooks y Excepciones Tipadas

```php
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
    exit('Firma inválida');
}
```

Todos los errores HTTP y respuestas `{ "success": false }` lanzan subclases de `Remesita\Exceptions\RemesitaException`: `ValidationException` (`400/422`), `AuthenticationException` (`401`), `PermissionException` (`403`), `KycRequiredException` (`403 KYC_REQUIRED`), `NotFoundException` (`404`), `ConflictException` (`409`), `RateLimitException` (`429`) y `TotpRequiredException` (`511`).

---

## Cobertura Completa (24 Operaciones)

Consulta la [Matriz de Referencia por Lenguaje](../docs/es/referencia-endpoints.md):

- **`$client->auth`**: `authenticate(?string $apiKey = null, ?string $apiSecret = null)`
- **`$client->account`**: `me()`, `updateProfile(array $payload)`, `listBusinesses()`, `lookupCode(string $code)`, `balance()`, `limits(?string $locale = null)`
- **`$client->paymentLinks`**: `create(array $payload)`, `list(string $businessUnitIdOrWallet, int $pg = 1, int $pgSize = 25)`, `delete(string $businessUnitId, string $id)`
- **`$client->paymentAuth`**: `initiate(array $payload)`, `initAuthorization(array $payload)`, `requestCode(array $payload)`, `validateCode(array $payload)`
- **`$client->orders`**: `create(array $payload)`, `get(string $reference)`, `budget(array $payload)`, `listP2p(array $query = [])`, `deliveryZones(string $iso2, array $query = [])`
- **`$client->wallet`**: `get()`, `transactions(int $pg = 1, int $pgSize = 25, array $filters = [])`, `exportTransactions(array $payload = [])`, `transfer(string $uid, array $payload, array $totpHeaders = [])`, `cancelTransfer(string $tid)`

---

## Pruebas

```bash
find src tests -name '*.php' -exec php -l {} +
php tests/run.php
```
