<p>
  <a href="../README.md">← All SDKs</a> · <strong>🇺🇸 English</strong> · 🇪🇸 <a href="./README.es.md">Español</a>
</p>

# Remesita TypeScript / Node.js SDK (`@remesita/sdk`)

![TypeScript](https://img.shields.io/badge/TypeScript-5.x-3178C6?style=flat-square)
![Node.js](https://img.shields.io/badge/Node.js-%3E%3D%2018-339933?style=flat-square)
![Dependencies](https://img.shields.io/badge/Runtime%20Dependencies-Zero-29E3B5?style=flat-square)

Official zero-runtime-dependency TypeScript / ESM SDK for Node.js (`>= 18`) targeting the Remesita REST API.

---

## Installation

### From GitHub Monorepo (available today) or npm

```bash
npm install "git+https://github.com/REMEXFULAP/remesita-sdks.git#path:typescript"
```

Or from a local clone / npm registry:

```bash
npm install @remesita/sdk
```

---

## Configuration

```ts
import { RemesitaClient } from '@remesita/sdk';

const client = new RemesitaClient({
  apiKey: process.env.REMESITA_API_KEY,
  apiSecret: process.env.REMESITA_API_SECRET,
});
```

| Option | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `baseUrl` | `string` | `https://api.remesita.com` | API base URL (trailing slash stripped automatically). |
| `apiKey` | `string` | `undefined` | Business API key for lazy auth & automatic `401` refresh. |
| `apiSecret` | `string` | `undefined` | Business API secret paired with `apiKey`. |
| `accessToken` | `string` | `undefined` | Pre-issued JWT (`Bearer ` prefix normalized automatically). |
| `timeoutMs` | `number` | `30000` | Request timeout in milliseconds. |
| `maxRetries` | `number` | `2` | Bounded `429` retries honoring `Retry-After`. |
| `fetch` / `transport` | function | `globalThis.fetch` | Custom HTTP adapter or test mock. |
| `sleeper` | `(ms: number) => Promise<void>` | timer | Custom sleep hook for deterministic tests. |

---

## Integration Recipes

### 1. Account, Businesses & Balances

```ts
const profile = await client.account.me();
const businesses = await client.account.listBusinesses();
const balance = await client.account.balance();
const limits = await client.account.limits('en');
```

### 2. Hosted Checkout (Payment Links)

```ts
const link = await client.paymentLinks.create({
  businessUnitId: 'bu_123',
  amount: 49.99,
  concept: 'Order #1042',
  feeAssumedBy: 'payer',
  ipnUrl: 'https://merchant.example.com/webhooks/remesita',
  successUrl: 'https://merchant.example.com/checkout/success',
  cancelUrl: 'https://merchant.example.com/checkout/cancel',
});
```

### 3. Reusable 2-Step Payer Authorization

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
  concept: 'Subscription Renewal',
  paymentAuthorizationToken: String(req.paymentAuthorizationToken),
});
```

### 4. Orders, Budget Quotes & Delivery Zones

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
  recipientName: 'Ana Perez',
  recipientPhone: '+5351234567',
  reference: 'ORD202612180001',
});

const status = await client.orders.get('ORD202612180001');
```

### 5. Wallet Transfers with `511` TOTP Step-Up

```ts
import { TotpRequiredError } from '@remesita/sdk';

try {
  await client.wallet.transfer('uid_target', { amount: 25, memo: 'Partner payout' });
} catch (err) {
  if (err instanceof TotpRequiredError) {
    await client.wallet.transfer(
      'uid_target',
      { amount: 25, memo: 'Partner payout' },
      { 'x-totp-code': '123456' },
    );
  }
}
```

### 6. Split Calculation Helper

```ts
import { calculateMerchantAmount } from '@remesita/sdk';

const merchantNet = calculateMerchantAmount(100, [
  { account: 'partner_1', fixed_amount: 10 },
  { account: 'partner_2', percentage_amount: 25 },
]); // 65
```

### 7. Webhook Verification & Typed Errors

```ts
import {
  KycRequiredError,
  RateLimitError,
  WebhookVerifier,
  verifySignature,
} from '@remesita/sdk';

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

All API errors and `{ success: false }` envelopes throw typed subclasses of `RemesitaError`: `ValidationError` (`400/422`), `AuthenticationError` (`401`), `PermissionError` (`403`), `KycRequiredError` (`403 KYC_REQUIRED`), `NotFoundError` (`404`), `ConflictError` (`409`), `RateLimitError` (`429`, `.retryAfter`), `TotpRequiredError` (`511`), and `WebhookSignatureError`.

---

## Complete API Reference (24 Operations)

See the [24-Endpoint Cross-SDK Matrix](../docs/en/endpoints-reference.md):

- **`client.auth`**: `authenticate(apiKey?, apiSecret?)`
- **`client.account`**: `me()`, `updateProfile(params)`, `listBusinesses()`, `lookupCode(code)`, `balance()`, `limits(locale?)`
- **`client.paymentLinks`**: `create(params)`, `list(businessUnitIdOrWallet, options?)`, `delete(businessUnitId, id)`
- **`client.paymentAuth`**: `initiate(params)`, `initAuthorization(params)`, `requestCode(params)`, `validateCode(params)`
- **`client.orders`**: `create(params)`, `get(reference)`, `budget(params)`, `listP2p(options?)`, `deliveryZones(iso2, options?)`
- **`client.wallet`**: `get()`, `transactions(pg?, pgSize?, filters?)`, `exportTransactions(params?)`, `transfer(uid, params, totpHeaders?)`, `cancelTransfer(tid)`

---

## Verification

```bash
npm install --no-audit --no-fund
npm run typecheck
npm run build
npm test
```
