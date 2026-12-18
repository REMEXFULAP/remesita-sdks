<p>
  <a href="../../README.md">← All SDKs</a> · <strong>🇺🇸 English</strong> · 🇪🇸 <a href="../es/autenticacion-y-seguridad.md">Español</a>
</p>

# Authentication, Security & Rate Limiting

Keep API secrets strictly server-side, rely on automatic Bearer token management, and handle TOTP step-up challenges cleanly.

---

## 1. Obtaining API Credentials

1. Create and verify a Remesita account with **identity verification (KYC)**.
2. Enable **TOTP 2FA** on your account (required before revealing API secrets).
3. Open [Remesita Business → Developer Settings](https://remesita.com/business/developer) to obtain:
   - `REMESITA_API_KEY`
   - `REMESITA_API_SECRET`
   - `REMESITA_WEBHOOK_SECRET` (used to validate incoming IPN webhook signatures)

> [!IMPORTANT]
> **KYC is enforced at the API & Developer Portal boundary.** Accounts without verified KYC receive HTTP `403` with `code: "KYC_REQUIRED"` when accessing restricted developer operations, mapped to `KycRequiredException` / `KycRequiredError`.

---

## 2. Authentication Modes Across All 6 SDKs

| Mode | Recommended For | Behavior |
| :--- | :--- | :--- |
| **`apiKey` + `apiSecret`** *(recommended)* | Backend services, workers, microservices | Lazily calls `POST /rest/v1/auth` on the first authenticated request, caches the token in memory, and refreshes once automatically on HTTP `401`. |
| **`accessToken`** | Short-lived jobs receiving an already issued JWT | Skips `POST /rest/v1/auth`. Automatically strips any redundant leading `Bearer ` prefix returned by upstream servers. |
| **Tokenless calls** | Public discovery endpoints | `orders.deliveryZones(...)` sends no `Authorization` header because `GET /rest/v1/operation/delivery-zone/{iso2}` is public. |

### Bearer Token Normalization Rule

When `POST /rest/v1/auth` returns `{ "accessToken": "Bearer rms_live_..." }`, every SDK strips the duplicate `Bearer ` prefix before storing `accessToken` and emits a single canonical header:

```http
Authorization: Bearer rms_live_...
```

---

## 3. Rate Limiting (`429 Retry-After`)

All six SDKs implement bounded automatic retries on HTTP `429`:

- Parses numeric seconds (`Retry-After: 2`) or HTTP-date timestamps cleanly.
- Retries up to `maxRetries` (default: `2`).
- Raises `RateLimitException` / `RateLimitError` (with `.retryAfter` / `GetRetryAfter()` metadata) only after retries are exhausted.

---

## 4. TOTP Step-Up Verification (`511`)

Sensitive wallet transfers (`POST /rest/v1/wallet/transfer/{uid}`) may require TOTP verification and return HTTP `511` (`TotpRequiredException` / `TotpRequiredError`). Pass the 6-digit TOTP code via:

- **PHP**: `$client->wallet->transfer($uid, ['amount' => 25, 'memo' => '...'], ['x-totp-code' => '123456'])`
- **TypeScript**: `client.wallet.transfer(uid, { amount: 25, memo: '...' }, { 'x-totp-code': '123456' })`
- **Python**: `client.wallet.transfer(uid, 25.0, memo="...", totp_code="123456")`
- **Go**: `client.Wallet.Transfer(ctx, uid, remesita.WalletTransferRequest{Amount: 25, Memo: "...", TotpCode: "123456"})`
- **Dart**: `client.wallet.transfer(uid, amount: 25.0, memo: '...', totpCode: '123456')`
- **C#**: `client.Wallet.TransferAsync(uid, 25m, memo: "...", totpCode: "123456")`

---

## 5. Production Security Checklist

- [ ] Store `REMESITA_API_KEY`, `REMESITA_API_SECRET`, and `REMESITA_WEBHOOK_SECRET` exclusively in server environment variables or a secret manager.
- [ ] Verify every incoming webhook with `WebhookVerifier` against the raw unparsed HTTP body bytes.
- [ ] Use unique idempotent `reference` values (5–30 alphanumeric characters, never prefixed with `OID`) when creating orders with `orders.create(...)`.
- [ ] Never send hardcoded synthetic placeholder phone numbers or card numbers to `https://api.remesita.com`.
- [ ] Handle `KycRequiredException` (`403`) and `TotpRequiredException` (`511`) explicitly instead of retrying blindly.
