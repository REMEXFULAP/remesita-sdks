<p>
  <a href="../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="./README.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# SDK Oficial de Remesita para Dart (`remesita_sdk`)

![Dart](https://img.shields.io/badge/Dart-%3E%3D%203.2-0175C2?style=flat-square)
![Dependencias](https://img.shields.io/badge/Dependencias%20de%20Runtime-Cero%20(solo%20stdlib)-29E3B5?style=flat-square)

SDK oficial sin dependencias externas para la API REST de Remesita (`Dart >= 3.2`, biblioteca estándar únicamente).

> [!CAUTION]
> Nunca incluyas `apiKey` ni `apiSecret` en compilaciones cliente de Flutter móvil o web. Utiliza este SDK únicamente en backends Dart (Shelf / Dart Frog / Serverpod) o servicios de servidor.

---

## Instalación

Agrega la dependencia Git en tu archivo `pubspec.yaml`:

```yaml
dependencies:
  remesita_sdk:
    git:
      url: https://github.com/REMEXFULAP/remesita-sdks.git
      path: dart
      ref: main
```

---

## Configuración

```dart
import 'dart:io';
import 'package:remesita_sdk/remesita_sdk.dart';

final client = RemesitaClient(
  apiKey: Platform.environment['REMESITA_API_KEY'],
  apiSecret: Platform.environment['REMESITA_API_SECRET'],
);
```

| Parámetro | Tipo | Valor por Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `baseUrl` | `String` | `https://api.remesita.com` | URL base de la API (normaliza barras finales). |
| `apiKey` | `String?` | `null` | Clave API para auth automática y renovación ante `401`. |
| `apiSecret` | `String?` | `null` | Secreto API asociado a `apiKey`. |
| `accessToken` | `String?` | `null` | Token JWT preemitido (limpia prefijos `Bearer ` duplicados). |
| `timeout` | `Duration` | `30s` | Tiempo máximo de espera por petición. |
| `maxRetries` | `int` | `2` | Reintentos acotados ante HTTP `429` respetando `Retry-After`. |
| `transport` | `HttpTransport?` | `dart:io` | Transporte HTTP intercambiable para mocks o pruebas. |
| `sleeper` | `Sleeper?` | `Future.delayed` | Función de espera inyectable para tests deterministas. |

---

## Ejemplos de Integración

### 1. Cuenta, Saldos y Límites

```dart
final profile = await client.account.getProfile();
final businesses = await client.account.listBusinesses();
final balance = await client.account.getBalance();
final limits = await client.account.getLimits(locale: 'es');
```

### 2. Checkout Alojado (Enlaces de Pago)

```dart
final link = await client.paymentLinks.create(
  concept: 'Orden #1042',
  businessUnitId: 'bu_123',
  amount: 49.99,
  feeAssumedBy: 'payer',
  ipnUrl: 'https://comercio.ejemplo.com/webhooks/remesita',
  successUrl: 'https://comercio.ejemplo.com/checkout/exito',
  cancelUrl: 'https://comercio.ejemplo.com/checkout/cancelado',
);
print(link['link']);
```

### 3. Autorización Reutilizable en 2 Pasos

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
  concept: 'Renovación de suscripción',
  account: '+5351234567',
  amount: 25.0,
  paymentAuthorizationToken: req['paymentAuthorizationToken'] as String,
);
```

### 4. Órdenes, Presupuestos y Zonas de Entrega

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
  recipientName: 'Ana Pérez',
  recipientPhone: '+5351234567',
  reference: 'ORD202612180001',
);

final status = await client.orders.get('ORD202612180001');
```

### 5. Transferencias Wallet con Verificación TOTP (`511`)

```dart
try {
  await client.wallet.transfer('uid_destino', amount: 25.0, memo: 'Pago asociado');
} on TotpRequiredException {
  await client.wallet.transfer(
    'uid_destino',
    amount: 25.0,
    memo: 'Pago asociado',
    totpCode: '123456',
  );
}
```

### 6. Cálculo Local de Comisiones

```dart
final calc = client.calculateMerchantAmount(
  desiredNetAmount: 100.0,
  fixFee: 1.0,
  percentFee: 0.05,
  feeAssumedBy: 'collector',
);
print(calc.chargeAmount); // 106.32
```

### 7. Verificación de Webhooks y Errores Tipados

```dart
final isValid = WebhookVerifier.verifySignature(
  rawBody,
  signatureHeader,
  webhookSecret,
  toleranceSeconds: 300,
);
```

Todos los errores HTTP y respuestas `{ "success": false }` lanzan subclases de `RemesitaException`: `ValidationException`, `AuthenticationException`, `PermissionException`, `KycRequiredException`, `NotFoundException`, `ConflictException`, `RateLimitException`, `TotpRequiredException` y `WebhookSignatureException`. Llama siempre a `client.close()` al finalizar.

---

## Cobertura Completa (24 Operaciones)

Consulta la [Matriz de Referencia por Lenguaje](../docs/es/referencia-endpoints.md):

- **`client.auth`**: `authenticate()`
- **`client.account`**: `getProfile()`, `updateProfile()`, `listBusinesses()`, `lookupByCode()`, `getBalance()`, `getLimits()`
- **`client.paymentLinks`**: `create()`, `list()`, `delete()`
- **`client.paymentAuth`**: `initiate()`, `initAuthorization()`, `requestCode()`, `validateCode()`
- **`client.orders`**: `create()`, `get()`, `quote()` / `budget()`, `listP2p()`, `getDeliveryZones()`
- **`client.wallet`**: `getSummary()`, `listTransactions()`, `exportTransactions()`, `transfer()`, `cancelTransfer()`

---

## Pruebas

```bash
dart analyze
dart run test/remesita_sdk_test.dart
```
