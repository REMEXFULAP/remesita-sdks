# Remesita Official Multi-Language SDKs

Unified, spec-first monorepo of official Remesita API SDKs sharing a single canonical OpenAPI 3.0 contract (`spec/openapi.json`) and cryptographic/auth test vectors (`spec/fixtures/contract-vectors.json`).

## Languages

| Language | Package Directory | Package / Module | Runtime Requirement |
| --- | --- | --- | --- |
| PHP | [`php/`](./php) | `remexfulap/remesita-sdk` | PHP >= 7.4 (`ext-curl`, `ext-json`) |
| TypeScript / Node.js | [`typescript/`](./typescript) | `@remesita/sdk` | Node.js >= 18 (`fetch`) |
| Python | [`python/`](./python) | `remesita-sdk` | Python >= 3.9 (stdlib only) |
| Go | [`go/`](./go) | `github.com/REMEXFULAP/remesita-sdks/go` | Go >= 1.21 (stdlib only) |
| Dart | [`dart/`](./dart) | `remesita_sdk` | Dart >= 3.2 (stdlib only) |
| C# / .NET | [`csharp/`](./csharp) | `Remesita.Sdk` | .NET >= 8.0 (stdlib only) |

## Shared Guarantees

Every SDK implements all 24 public Remesita API operations across 6 resource groups (`auth`, `account`, `paymentLinks`, `paymentAuth`, `orders`, `wallet`) plus HMAC-SHA256 webhook verification:

1. **Default base URL**: `https://api.remesita.com` (never the web origin).
2. **Bearer token normalization**: automatically strips redundant `Bearer ` prefixes returned by `POST /rest/v1/auth` and emits a single `Authorization: Bearer <token>` header.
3. **Automatic token acquisition & 401 refresh**: lazily authenticates when `apiKey` + `apiSecret` are configured and retries once on HTTP `401`.
4. **Rate-limit backoff**: bounded retry on HTTP `429` honoring `Retry-After`.
5. **Strict error typing**: dedicated errors for `400/422` validation, `401` auth, `403` permission / `KYC_REQUIRED`, `404` not found, `429` rate limit, `511` TOTP step-up required, and soft-200 `{ success: false }` envelopes.
6. **HMAC-SHA256 webhook verification**: constant-time signature validation supporting both timestamped (`t=<ts>,v1=<hex>`) and raw hex headers.

## Authentication Note

API credentials (`apiKey`, `apiSecret`) and developer documentation require an identity-verified (KYC) Remesita account with TOTP 2FA enabled on credential reveal. Keep credentials strictly server-side in environment variables (`REMESITA_API_KEY`, `REMESITA_API_SECRET`).
