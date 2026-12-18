<p>
  <a href="../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="./README.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# SDK Oficial de Remesita para TypeScript / Node.js (`@remesita/sdk`)

![TypeScript](https://img.shields.io/badge/TypeScript-5.x-3178C6?style=flat-square)
![Node.js](https://img.shields.io/badge/Node.js-%3E%3D%2018-339933?style=flat-square)
![Dependencias](https://img.shields.io/badge/Dependencias%20de%20Runtime-Cero-29E3B5?style=flat-square)

SDK oficial ESM/TypeScript sin dependencias de runtime para Node.js (`>= 18`) orientado a la API REST de Remesita.

---

## Instalación

### Desde el Monorepo en GitHub o npm

```bash
npm install "git+https://github.com/REMEXFULAP/remesita-sdks.git#path:typescript"
```

O desde el registro npm:

```bash
npm install @remesita/sdk
```

---

## Configuración

```ts
import { RemesitaClient } from '@remesita/sdk';

const client = new RemesitaClient({
  apiKey: process.env.REMESITA_API_KEY,
  apiSecret: process.env.REMESITA_API_SECRET,
});
```

| Opción | Tipo | Valor por Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `baseUrl` | `string` | `https://api.remesita.com` | URL base de la API (normaliza barras finales). |
| `apiKey` | `string` | `undefined` | Clave API de negocio para auth automática y refresh ante `401`. |
| `apiSecret` | `string` | `undefined` | Secreto API asociado a `apiKey`. |
| `accessToken` | `string` | `undefined` | Token JWT preemitido (`Bearer ` duplicado se limpia automáticamente). |
| `timeoutMs` | `number` | `30000` | Tiempo máximo de espera en milisegundos. |
| `maxRetries` | `number` | `2` | Reintentos automáticos ante HTTP `429` respetando `Retry-After`. |
| `fetch` / `transport` | función | `globalThis.fetch` | Transporte HTTP personalizado para tests o entornos especiales. |
| `sleeper` | `(ms: number) => Promise<void>` | temporizador | Hook de espera inyectable para pruebas unitarias. |

---

## Ejemplos de Integración

### 1. Cuenta, Negocios y Saldos

```ts
const profile = await client.account.me();
const businesses = await client.account.listBusinesses();
const balance = await client.account.balance();
const limits = await client.account.limits('es');
```

### 2. Checkout Alojado (Enlaces de Pago)

```ts
const link = await client.paymentLinks.create({
  businessUnitId: 'bu_123',
  amount: 49.99,
  concept: 'Orden #1042',
  feeAssumedBy: 'payer',
  ipnUrl: 'https://comercio.ejemplo.com/webhooks/remesita',
  successUrl: 'https://comercio.ejemplo.com/checkout/exito',
  cancelUrl: 'https://comercio.ejemplo.com/checkout/cancelado',
});
```

### 3. Autorización Reutilizable en 2 Pasos

```ts
const init = await client.paymentAuth.initAuthorization({
  businessUnitId: 'bu_123',
  account: '+5351234567',
  feeAssumedBy: 'collector',
});

const req = await client.paymentAuth.requestCode({
  paymentSession: String(init.paymentSession),
  channel: 'whatsapp',
});

await client.paymentAuth.validateCode({
  paymentSession: String(init.paymentSession),
  paymentAuthorizationToken: String(req.paymentAuthorizationToken),
  code: '654321',
});

const charge = await client.paymentAuth.initiate({
  businessUnitId: 'bu_123',
  account: '+5351234567',
  amount: 25.0,
  concept: 'Renovación de suscripción',
  paymentAuthorizationToken: String(req.paymentAuthorizationToken),
});
```

### 4. Órdenes, Presupuestos y Zonas de Entrega

```ts
const quote = await client.orders.budget({
  sku: 'CASH_CUP',
  recipientAmount: 5000,
  recipientIso: 'CU',
});

const zones = await client.orders.deliveryZones('CU', { currency: 'USD' });

const order = await client.orders.create({
  businessUnitId: 'bu_123',
  sku: 'CASH_CUP',
  recipientAmount: 100.0,
  recipientAccount: '9200000000000000',
  recipientName: 'Ana Pérez',
  recipientPhone: '+5351234567',
  reference: 'ORD202612180001',
});

const status = await client.orders.get('ORD202612180001');
```

### 5. Transferencias Wallet con Verificación TOTP (`511`)

```ts
import { TotpRequiredError } from '@remesita/sdk';

try {
  await client.wallet.transfer('uid_destino', { amount: 25, memo: 'Pago asociado' });
} catch (err) {
  if (err instanceof TotpRequiredError) {
    await client.wallet.transfer(
      'uid_destino',
      { amount: 25, memo: 'Pago asociado' },
      { 'x-totp-code': '123456' },
    );
  }
}
```

### 6. Cálculo Local de Repartos (Splits)

```ts
import { calculateMerchantAmount } from '@remesita/sdk';

const merchantNet = calculateMerchantAmount(100, [
  { account: 'partner_1', fixed_amount: 10 },
  { account: 'partner_2', percentage_amount: 25 },
]); // 65
```

### 7. Verificación de Webhooks y Errores Tipados

```ts
import { WebhookVerifier, verifySignature } from '@remesita/sdk';

const isValid = verifySignature(
  rawBody,
  signatureHeader,
  process.env.REMESITA_WEBHOOK_SECRET!,
);

const verifier = new WebhookVerifier(process.env.REMESITA_WEBHOOK_SECRET!, {
  toleranceSeconds: 300,
});
const event = verifier.constructEvent(rawBody, signatureHeader);
```

Todos los errores HTTP y sobres `{ success: false }` lanzan subclases de `RemesitaError`: `ValidationError` (`400/422`), `AuthenticationError` (`401`), `PermissionError` (`403`), `KycRequiredError` (`403 KYC_REQUIRED`), `NotFoundError` (`404`), `ConflictError` (`409`), `RateLimitError` (`429`, `.retryAfter`), `TotpRequiredError` (`511`) y `WebhookSignatureError`.

---

## Cobertura Completa (24 Operaciones)

Consulta la [Matriz de Referencia por Lenguaje](../docs/es/referencia-endpoints.md):

- **`client.auth`**: `authenticate(apiKey?, apiSecret?)`
- **`client.account`**: `me()`, `updateProfile(params)`, `listBusinesses()`, `lookupCode(code)`, `balance()`, `limits(locale?)`
- **`client.paymentLinks`**: `create(params)`, `list(businessUnitIdOrWallet, options?)`, `delete(businessUnitId, id)`
- **`client.paymentAuth`**: `initiate(params)`, `initAuthorization(params)`, `requestCode(params)`, `validateCode(params)`
- **`client.orders`**: `create(params)`, `get(reference)`, `budget(params)`, `listP2p(options?)`, `deliveryZones(iso2, options?)`
- **`client.wallet`**: `get()`, `transactions(pg?, pgSize?, filters?)`, `exportTransactions(params?)`, `transfer(uid, params, totpHeaders?)`, `cancelTransfer(tid)`

---

## Verificación

```bash
npm install --no-audit --no-fund
npm run typecheck
npm run build
npm test
```
