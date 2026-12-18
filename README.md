<div align="center">

<img src="./assets/remesita-logo.png" alt="Remesita" height="44" />

# Remesita Official Multi-Language SDKs

**Unified, spec-first, zero-dependency client libraries for the Remesita REST API.**  
24 verified operations · Automatic token refresh · `Retry-After` backoff · Constant-time HMAC-SHA256 webhooks.

<p>
  <strong>🇺🇸 <a href="./README.md">English</a></strong> · 🇪🇸 <a href="./README.es.md">Español</a>
</p>

[![CI Matrix](https://github.com/REMEXFULAP/remesita-sdks/actions/workflows/ci.yml/badge.svg)](https://github.com/REMEXFULAP/remesita-sdks/actions/workflows/ci.yml)
![OpenAPI 3.0](https://img.shields.io/badge/OpenAPI-3.0.3-20B6E0?style=flat-square)
![Languages](https://img.shields.io/badge/SDKs-6%20Languages-29E3B5?style=flat-square)
![Runtime Deps](https://img.shields.io/badge/Runtime%20Dependencies-Zero-0EA5E9?style=flat-square)
[![License: MIT](https://img.shields.io/badge/License-MIT-slate?style=flat-square)](./LICENSE)
[![Status](https://img.shields.io/badge/API%20Status-Live-29E3B5?style=flat-square)](https://status.remesita.com/status/remesita)

<p>
  <a href="https://remesita.com/api-docs">Developer Portal</a> ·
  <a href="https://remesita.com/business/developer">API Credentials</a> ·
  <a href="./spec/openapi.json">OpenAPI 3.0 Spec</a> ·
  <a href="./docs/en/endpoints-reference.md">24-Endpoint Matrix</a> ·
  <a href="https://wordpress-demo.remesita.com/">Live Sandbox Demo</a>
</p>

<img src="./assets/hero-banner.png" alt="Remesita SDKs Developer Platform" width="100%" />

</div>

---

## Pick Your SDK

Every runtime in this monorepo implements all **24 public Remesita API endpoints** with zero external third-party runtime dependencies, shared error semantics, and identical HMAC-SHA256 webhook verification.

| Language | Package / Module | Runtime Requirement | Install from GitHub / Monorepo | Documentation |
| :--- | :--- | :--- | :--- | :--- |
| **PHP** | `remexfulap/remesita-sdk` | `PHP >= 7.4` (`ext-curl`, `ext-json`) | Path / VCS repository → [`php/`](./php) | [🇺🇸 English](./php/README.md) · [🇪🇸 Español](./php/README.es.md) |
| **TypeScript / Node** | `@remesita/sdk` | `Node.js >= 18` (`fetch`) | `npm install "git+https://github.com/REMEXFULAP/remesita-sdks.git#path:typescript"` *(or local `./typescript`)* | [🇺🇸 English](./typescript/README.md) · [🇪🇸 Español](./typescript/README.es.md) |
| **Python** | `remesita-sdk` | `Python >= 3.9` (stdlib only) | `pip install "git+https://github.com/REMEXFULAP/remesita-sdks.git#subdirectory=python"` | [🇺🇸 English](./python/README.md) · [🇪🇸 Español](./python/README.es.md) |
| **Go** | `github.com/REMEXFULAP/remesita-sdks/go` | `Go >= 1.21` (stdlib only) | `go get github.com/REMEXFULAP/remesita-sdks/go@main` | [🇺🇸 English](./go/README.md) · [🇪🇸 Español](./go/README.es.md) |
| **Dart / Flutter** | `remesita_sdk` | `Dart >= 3.2` (stdlib only) | Git `pubspec.yaml` dependency → `path: dart` | [🇺🇸 English](./dart/README.md) · [🇪🇸 Español](./dart/README.es.md) |
| **C# / .NET** | `Remesita.Sdk` | `.NET >= 8.0` (stdlib only) | Project reference → `csharp/src/Remesita.Sdk/Remesita.Sdk.csproj` | [🇺🇸 English](./csharp/README.md) · [🇪🇸 Español](./csharp/README.es.md) |

---

## Spec-First Architecture

<p align="center">
  <img src="./assets/architecture-en.svg" alt="Remesita SDKs Spec-First Architecture" width="100%" />
</p>

All six SDKs are verified continuously in GitHub Actions against [`spec/openapi.json`](./spec/openapi.json) and shared test fixtures in [`spec/fixtures/contract-vectors.json`](./spec/fixtures/contract-vectors.json):

| Guarantee | Behavior Across All 6 SDKs |
| :--- | :--- |
| **Canonical Base URL** | Defaults to `https://api.remesita.com` (never the marketing web host) with trailing slashes normalized. |
| **Bearer Token Normalization** | Automatically strips duplicate `Bearer ` prefixes returned by `POST /rest/v1/auth` and emits a single `Authorization: Bearer <token>` header. |
| **Lazy Auth & 401 Refresh** | Authenticates automatically on the first request when `apiKey` + `apiSecret` are configured, and re-authenticates once on HTTP `401`. |
| **Bounded `429` Backoff** | Retries rate-limited requests honoring the server `Retry-After` header with deterministic backoff hooks for testing. |
| **Typed Exceptions & Soft-200** | Maps `400/422`, `401`, `403`, `403 KYC_REQUIRED`, `404`, `409`, `429`, `511`, and HTTP `200 { "success": false }` payloads to typed errors. |
| **HMAC-SHA256 Webhooks** | Validates both timestamped (`t=<ts>,v1=<hex>`) headers with replay protection and legacy raw hex signatures in constant time. |

---

## 5-Minute Quick Start

Set your server-side credentials once from [Remesita Business Developer Settings](https://remesita.com/business/developer):

```bash
export REMESITA_API_KEY="your_api_key"
export REMESITA_API_SECRET="your_api_secret"
export REMESITA_WEBHOOK_SECRET="whsec_your_secret"
```

> [!CAUTION]
> **Keep credentials strictly server-side.** Never embed `REMESITA_API_KEY`, `REMESITA_API_SECRET`, or webhook secrets in browser JavaScript, mobile app binaries, or public repositories.

<details open>
<summary><strong>PHP (&gt;= 7.4)</strong> — Initialize, create hosted checkout link, verify webhook</summary>

```php
<?php

use Remesita\RemesitaClient;
use Remesita\Webhooks\WebhookVerifier;

$client = new RemesitaClient([
    'apiKey' => getenv('REMESITA_API_KEY'),
    'apiSecret' => getenv('REMESITA_API_SECRET'),
]);

// 1. Check account profile and available balance
$profile = $client->account->me();
$balance = $client->account->balance();

// 2. Create a hosted checkout payment link
$link = $client->paymentLinks->create([
    'businessUnitId' => 'bu_123',
    'amount' => 49.99,
    'concept' => 'Order #1042',
    'feeAssumedBy' => 'payer',
    'ipnUrl' => 'https://merchant.example.com/webhooks/remesita',
    'successUrl' => 'https://merchant.example.com/checkout/success',
    'cancelUrl' => 'https://merchant.example.com/checkout/cancel',
]);

// 3. Verify incoming webhook inside your IPN controller
$rawBody = file_get_contents('php://input');
$signature = $_SERVER['HTTP_X_REMESITA_SIGNATURE'] ?? '';

if (!WebhookVerifier::verifySignature($rawBody, $signature, getenv('REMESITA_WEBHOOK_SECRET'))) {
    http_response_code(400);
    exit('Invalid signature');
}
```

</details>

<details open>
<summary><strong>TypeScript / Node.js (&gt;= 18)</strong> — Initialize, create hosted checkout link, verify webhook</summary>

```ts
import { RemesitaClient, verifySignature } from '@remesita/sdk';

const client = new RemesitaClient({
  apiKey: process.env.REMESITA_API_KEY,
  apiSecret: process.env.REMESITA_API_SECRET,
});

// 1. Check account profile and available balance
const profile = await client.account.me();
const balance = await client.account.balance();

// 2. Create a hosted checkout payment link
const link = await client.paymentLinks.create({
  businessUnitId: 'bu_123',
  amount: 49.99,
  concept: 'Order #1042',
  feeAssumedBy: 'payer',
  ipnUrl: 'https://merchant.example.com/webhooks/remesita',
  successUrl: 'https://merchant.example.com/checkout/success',
  cancelUrl: 'https://merchant.example.com/checkout/cancel',
});

// 3. Verify incoming webhook inside your HTTP handler (pass raw unparsed body)
const isValid = verifySignature(
  rawBody,
  req.headers['x-remesita-signature'] as string,
  process.env.REMESITA_WEBHOOK_SECRET!,
);
```

</details>

<details>
<summary><strong>Python (&gt;= 3.9)</strong> — Initialize, create hosted checkout link, verify webhook</summary>

```python
import os
from remesita import RemesitaClient, WebhookVerifier

client = RemesitaClient(
    api_key=os.environ["REMESITA_API_KEY"],
    api_secret=os.environ["REMESITA_API_SECRET"],
)

profile = client.account.get_profile()
balance = client.account.get_balance()

link = client.payment_links.create(
    "Order #1042",
    business_unit_id="bu_123",
    amount=49.99,
    fee_assumed_by="payer",
    ipn_url="https://merchant.example.com/webhooks/remesita",
)

verifier = WebhookVerifier(os.environ["REMESITA_WEBHOOK_SECRET"])
event = verifier.construct_event(raw_body, request_headers["X-Remesita-Signature"])
```

</details>

<details>
<summary><strong>Go (&gt;= 1.21)</strong> — Initialize, create hosted checkout link, verify webhook</summary>

```go
package main

import (
	"context"
	"log"
	"os"

	remesita "github.com/REMEXFULAP/remesita-sdks/go"
)

func main() {
	ctx := context.Background()
	client := remesita.NewClient(
		remesita.WithCredentials(os.Getenv("REMESITA_API_KEY"), os.Getenv("REMESITA_API_SECRET")),
	)

	amount := 49.99
	link, err := client.PaymentLinks.Create(ctx, remesita.CreatePaymentLinkRequest{
		BusinessUnitID: "bu_123",
		Amount:         &amount,
		Concept:        "Order #1042",
		FeeAssumedBy:   "payer",
		IpnURL:         "https://merchant.example.com/webhooks/remesita",
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Checkout URL:", link.Link)

	verifier, _ := remesita.NewWebhookVerifier(os.Getenv("REMESITA_WEBHOOK_SECRET"))
	_ = verifier
}
```

</details>

<details>
<summary><strong>Dart (&gt;= 3.2)</strong> — Initialize, create hosted checkout link, verify webhook</summary>

```dart
import 'dart:io';
import 'package:remesita_sdk/remesita_sdk.dart';

Future<void> main() async {
  final client = RemesitaClient(
    apiKey: Platform.environment['REMESITA_API_KEY'],
    apiSecret: Platform.environment['REMESITA_API_SECRET'],
  );

  try {
    final profile = await client.account.getProfile();
    final link = await client.paymentLinks.create(
      concept: 'Order #1042',
      businessUnitId: 'bu_123',
      amount: 49.99,
      feeAssumedBy: 'payer',
      ipnUrl: 'https://merchant.example.com/webhooks/remesita',
    );
    print('${profile['email']} -> ${link['link']}');
  } finally {
    client.close();
  }
}
```

</details>

<details>
<summary><strong>C# / .NET 8</strong> — Initialize, create hosted checkout link, verify webhook</summary>

```csharp
using Remesita.Sdk;
using Remesita.Sdk.Webhooks;

using var client = new RemesitaClient(
    apiKey: Environment.GetEnvironmentVariable("REMESITA_API_KEY"),
    apiSecret: Environment.GetEnvironmentVariable("REMESITA_API_SECRET"));

var profile = await client.Account.GetProfileAsync();
var link = await client.PaymentLinks.CreateAsync(
    concept: "Order #1042",
    businessUnitId: "bu_123",
    amount: 49.99m,
    feeAssumedBy: "payer",
    ipnUrl: "https://merchant.example.com/webhooks/remesita");

bool valid = WebhookVerifier.VerifySignature(
    rawBody,
    signatureHeader,
    Environment.GetEnvironmentVariable("REMESITA_WEBHOOK_SECRET")!,
    toleranceSeconds: 300);
```

</details>

---

## Core Integration Flows

### Hosted Checkout & Webhook Lifecycle

<p align="center">
  <img src="./assets/payment-flow-en.svg" alt="Remesita Hosted Checkout and Webhook Flow" width="100%" />
</p>

### Authentication & Automatic `401` Recovery

```mermaid
sequenceDiagram
    autonumber
    participant App as Merchant Backend
    participant SDK as Remesita SDK
    participant API as Remesita API

    App->>SDK: client.account.balance()
    SDK->>API: POST /rest/v1/auth { api_key, api_secret }
    API-->>SDK: 200 { accessToken: "Bearer ..." }
    Note over SDK: Strips duplicate "Bearer " prefix
    SDK->>API: GET /rest/v1/balance (Authorization: Bearer <token>)
    alt Token expired mid-flight
        API-->>SDK: 401 Unauthorized
        SDK->>API: POST /rest/v1/auth (single auto-refresh)
        API-->>SDK: 200 { accessToken: "<fresh>" }
        SDK->>API: GET /rest/v1/balance (retry once)
    end
    API-->>SDK: 200 JSON balance payload
    SDK-->>App: Parsed response
```

### Reusable 2-Step Payer Authorization & `511` TOTP Step-Up

<details>
<summary>View 2-Step Payment Authorization & Wallet TOTP sequence diagrams</summary>

```mermaid
sequenceDiagram
    autonumber
    participant Backend as Merchant Backend
    participant API as Remesita API
    participant Payer as Customer Channel (Email / SMS / Telegram / Push)

    Backend->>API: POST /rest/v1/payment/authorization/init
    API-->>Backend: { status, options, paymentSession }
    Backend->>API: POST /rest/v1/payment/authorization/request { paymentSession, channel }
    API->>Payer: Sends one-time verification code
    API-->>Backend: { status, paymentSession, paymentAuthorizationToken }
    Backend->>API: POST /rest/v1/payment/authorization/validate { paymentSession, paymentAuthorizationToken, code }
    API-->>Backend: Authorization approved (token active)
    Backend->>API: POST /rest/v1/payment/initiate { paymentAuthorizationToken, amount, concept }
    API-->>Backend: Authorized payment result
```

```mermaid
sequenceDiagram
    autonumber
    participant Backend as Merchant Backend
    participant API as Remesita API

    Backend->>API: POST /rest/v1/wallet/transfer/{uid} { amount, memo }
    API-->>Backend: 511 TotpRequiredError (TOTP step-up required)
    Backend->>API: POST /rest/v1/wallet/transfer/{uid} + x-totp-code: "123456"
    API-->>Backend: 200 Transfer queued/completed
```

</details>

---

## 24-Endpoint Coverage

| Resource Group | Operations | Highlighted Use Cases |
| :--- | :---: | :--- |
| **`auth`** | 1 | Exchange `api_key` + `api_secret` for short-lived Bearer JWT (`POST /rest/v1/auth`). |
| **`account`** | 6 | Profile read/update, business unit listing, referral code lookup, consolidated balances, tier limits. |
| **`paymentLinks`** | 3 | Create hosted checkout URLs, paginate links per business/wallet, delete unused links. |
| **`paymentAuth`** | 4 | Initiate direct charges (`feeAssumedBy` normalized automatically) and run 2FA payer authorization. |
| **`orders`** | 5 | Create orders (`PUT /rest/v1/operation/order`), inspect order status, calculate quotations, P2P & delivery zones. |
| **`wallet`** | 5 | Wallet summary, paginated transaction history, CSV/email export, P2P/C2C transfer (`x-totp-code`), cancel scheduled transfers. |

See the complete cross-language mapping in the **[24-Endpoint Reference Matrix](./docs/en/endpoints-reference.md)**.

---

## Error Handling & Security Contract

| HTTP Status / Code | Typed SDK Error | Recommended Action |
| :--- | :--- | :--- |
| `400` / `422` | `ValidationException` / `ValidationError` | Inspect field errors and correct request parameters before retrying. |
| `401` | `AuthenticationException` / `AuthenticationError` | SDK retries once automatically with fresh auth; if still `401`, check `apiKey` and `apiSecret`. |
| `403` (`KYC_REQUIRED`) | `KycRequiredException` / `KycRequiredError` | Direct the account owner to complete identity verification (KYC) in Remesita. |
| `403` | `PermissionException` / `PermissionError` | Verify business unit ownership and API credentials status. |
| `404` | `NotFoundException` / `NotFoundError` | Resource ID or order reference does not exist or belongs to another account. |
| `409` | `ConflictException` / `ConflictError` | Handle duplicate idempotency `reference` / state conflict cleanly. |
| `429` | `RateLimitException` / `RateLimitError` | SDK backs off automatically honoring `Retry-After` up to `maxRetries`. |
| `511` | `TotpRequiredException` / `TotpRequiredError` | Supply a fresh 6-digit TOTP code (`x-totp-code`) or transfer authorization code. |
| `200` (`success: false`) | `RemesitaException` / `RemesitaError` | Business-level rejection returned in envelope; do not treat as success. |

---

## Deep-Dive Documentation

| Guide | English | Español |
| :--- | :--- | :--- |
| **Authentication, Secrets & Rate Limiting** | [Authentication & Security Guide](./docs/en/authentication-and-security.md) | [Guía de Autenticación y Seguridad](./docs/es/autenticacion-y-seguridad.md) |
| **Checkout Flows & Webhook Verification** | [Webhooks & Payments Guide](./docs/en/webhooks-and-payments.md) | [Guía de Webhooks y Pagos](./docs/es/webhooks-y-pagos.md) |
| **Complete Cross-SDK Method Matrix (24 APIs)** | [24-Endpoint Reference](./docs/en/endpoints-reference.md) | [Referencia de 24 Endpoints](./docs/es/referencia-endpoints.md) |
| **OpenAPI 3.0 & Contract Fixtures** | [`spec/openapi.json`](./spec/openapi.json) · [`contract-vectors.json`](./spec/fixtures/contract-vectors.json) | [`spec/openapi.json`](./spec/openapi.json) · [`contract-vectors.json`](./spec/fixtures/contract-vectors.json) |

---

## For AI Coding Agents

Give your coding agent (`Claude Code`, `Cursor`, `Antigravity`, `Copilot`) these canonical files when integrating Remesita:

- **Canonical OpenAPI Contract**: [`spec/openapi.json`](./spec/openapi.json)
- **Live Interactive Portal & `llms.txt` Export**: [`https://remesita.com/api-docs`](https://remesita.com/api-docs)
- **Cross-SDK Verification Fixtures**: [`spec/fixtures/contract-vectors.json`](./spec/fixtures/contract-vectors.json)

---

## Running Tests Locally

Each SDK runs standalone offline unit tests against shared contract vectors (no live credentials required):

```bash
# PHP (>= 7.4)
(cd php && find src tests -name '*.php' -exec php -l {} + && php tests/run.php)

# TypeScript / Node.js (>= 18)
(cd typescript && npm install --no-audit --no-fund && npm run typecheck && npm run build && npm test)

# Python (>= 3.9)
(cd python && PYTHONPATH=src python3 -m unittest discover -s tests -v)

# Go (>= 1.21)
(cd go && go vet ./... && go test -v ./...)

# Dart (>= 3.2)
(cd dart && dart analyze && dart run test/remesita_sdk_test.dart)

# C# (.NET 8)
(cd csharp && dotnet test --configuration Release)
```

---

## License

Released under the [MIT License](./LICENSE).
