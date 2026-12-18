# Remesita TypeScript / Node.js SDK (`@remesita/sdk`)

Official zero-runtime-dependency TypeScript / ESM SDK for Node.js (>= 18) targeting the Remesita REST API.

## Installation

```bash
npm install @remesita/sdk
```

## Quick Start

```ts
import { RemesitaClient } from '@remesita/sdk';

const client = new RemesitaClient({
  apiKey: process.env.REMESITA_API_KEY,
  apiSecret: process.env.REMESITA_API_SECRET,
});

// Lazily authenticates on first request and refreshes automatically once on HTTP 401
const profile = await client.account.me();
const balance = await client.account.balance();
```

### Configuration Options

- `baseUrl` (`string`, default `https://api.remesita.com`, trailing slash stripped)
- `apiKey` & `apiSecret` (`string`) for lazy auth and automatic `401` re-authentication
- `accessToken` (`string`) pre-issued token (any leading `Bearer ` prefix is normalized automatically)
- `timeoutMs` (`number`, default `30000`)
- `maxRetries` (`number`, default `2`) for bounded HTTP `429` retries honoring `Retry-After`
- `fetch` / `transport` & `sleeper` for custom HTTP transport or deterministic testing

## Resources (24 Operations)

- **`client.auth`**: `authenticate(apiKey?, apiSecret?)`
- **`client.account`**: `me()`, `updateProfile(params)`, `listBusinesses()`, `lookupCode(code)`, `balance()`, `limits(locale?)`
- **`client.paymentLinks`**: `create(params)`, `list(businessUnitIdOrWallet, options?)`, `delete(businessUnitId, id)`
- **`client.paymentAuth`**: `initiate(params)` (normalizes `feeAssumedBy` from `feeAassumedBy`), `initAuthorization(params)`, `requestCode(params)`, `validateCode(params)`
- **`client.orders`**: `create(params)`, `get(reference)`, `budget(params)`, `listP2p(options?)`, `deliveryZones(iso2, options?)`
- **`client.wallet`**: `get()`, `transactions(pg?, pgSize?, filters?)`, `exportTransactions(params?)`, `transfer(uid, params, totpHeaders?)`, `cancelTransfer(tid)`

### Split Calculation Helper

```ts
import { calculateMerchantAmount } from '@remesita/sdk';

const merchantNet = calculateMerchantAmount(100, [
  { account: 'partner_1', fixed_amount: 10 },
  { account: 'partner_2', percentage_amount: 25 },
]); // 65
```

## Error Handling

All HTTP errors and soft-200 (`success: false`) envelopes throw typed subclasses of `RemesitaError`:

- `ValidationError` (`400`, `422`)
- `AuthenticationError` (`401`)
- `PermissionError` (`403`) and `KycRequiredError` (`code === 'KYC_REQUIRED'`, extends `PermissionError`)
- `NotFoundError` (`404`)
- `RateLimitError` (`429`, exposes `retryAfter`)
- `TotpRequiredError` (`511`)

## Webhooks

```ts
import { WebhookVerifier, signPayload, verifySignature } from '@remesita/sdk';

const isValid = verifySignature(
  rawBody,
  signatureHeader,
  process.env.REMESITA_WEBHOOK_SECRET!
);

// Supports both timestamped (`t=<ts>,v1=<hex>`) and raw hex signatures:
const stamped = signPayload(rawBody, secret, Math.floor(Date.now() / 1000));
const rawHex = WebhookVerifier.signPayload(rawBody, secret);
```

## Verification

```bash
npm install --no-audit --no-fund
npm run build
npm run typecheck
npm test
```
