<p>
  <a href="../../README.md">← All SDKs</a> · <strong>🇺🇸 English</strong> · 🇪🇸 <a href="../es/webhooks-y-pagos.md">Español</a>
</p>

# Hosted Checkout, 2-Step Payment Auth & Webhook Verification

Choose the right payment integration flow for your product and validate incoming webhooks safely against raw request bytes.

<p align="center">
  <img src="../../assets/payment-flow-en.svg" alt="Remesita Payment and Webhook Lifecycle" width="100%" />
</p>

---

## 1. Choosing Your Payment Flow

| Flow | Best For | Primary Endpoints |
| :--- | :--- | :--- |
| **Hosted Checkout (Payment Links)** | E-commerce checkouts, invoices, payment buttons | `POST /rest/v1/payment-link` → redirect customer to `link` |
| **Direct & 2-Step Payer Authorization** | Recurring subscriptions, stored-payer tokenization, custom UI | `POST /rest/v1/payment/authorization/init` → `request` → `validate` → `POST /rest/v1/payment/initiate` |

> [!TIP]
> **`feeAssumedBy` Normalization Built In:** All 6 SDKs normalize responses from `POST /rest/v1/payment/initiate`, reading both canonical `feeAssumedBy` and legacy backend alias `feeAassumedBy`.

---

## 2. Webhook Signature Format

Remesita signs IPN notifications with **HMAC-SHA256**:

| Header Format | Signed Payload | Replay Protection |
| :--- | :--- | :--- |
| **`t=<unix_ts>,v1=<hex_sig>`** *(recommended)* | `<unix_ts>.<raw_body>` | Enforces `toleranceSeconds` (default `300s`). Rejects stale/future timestamps and accepts multiple `v1=` signatures for zero-downtime key rotation. |
| **`<raw_hex_sig>`** *(legacy)* | `<raw_body>` | Verified in constant time using `hash_equals` / `timingSafeEqual` / `hmac.compare_digest`. |

> [!CAUTION]
> **Always hash raw HTTP request bytes.** Do NOT re-serialize parsed JSON (`JSON.stringify(req.body)`), as whitespace or key-order changes invalidate the HMAC digest.

---

## 3. Production Webhook Handlers (All 6 Languages)

<details open>
<summary><strong>TypeScript (Express / Node.js)</strong></summary>

```ts
import express from 'express';
import { RemesitaClient, WebhookVerifier } from '@remesita/sdk';

const app = express();
const remesita = new RemesitaClient({
  apiKey: process.env.REMESITA_API_KEY,
  apiSecret: process.env.REMESITA_API_SECRET,
});

app.post(
  '/webhooks/remesita',
  express.raw({ type: 'application/json' }),
  async (req, res) => {
    const rawBody = req.body as Buffer;
    const sig = req.header('X-Remesita-Signature') ?? '';

    const verifier = new WebhookVerifier(process.env.REMESITA_WEBHOOK_SECRET!, {
      toleranceSeconds: 300,
    });

    if (!verifier.verify(rawBody, sig)) {
      return res.status(400).send('Invalid signature');
    }

    const event = verifier.constructEvent(rawBody, sig);
    // Optional defense-in-depth: confirm status directly from API before fulfilling
    if (typeof event.reference === 'string') {
      const order = await remesita.orders.get(event.reference);
      // Fulfill order idempotently using event.reference
      console.log('Verified order:', order);
    }

    return res.status(200).json({ received: true });
  },
);
```

</details>

<details open>
<summary><strong>PHP</strong></summary>

```php
<?php

use Remesita\Exceptions\WebhookSignatureException;
use Remesita\RemesitaClient;
use Remesita\Webhooks\WebhookVerifier;

$rawBody = file_get_contents('php://input');
$signature = $_SERVER['HTTP_X_REMESITA_SIGNATURE'] ?? '';
$secret = getenv('REMESITA_WEBHOOK_SECRET');

try {
    $event = WebhookVerifier::constructEvent($rawBody, $signature, $secret, 300);
} catch (WebhookSignatureException $e) {
    http_response_code(400);
    exit('Invalid webhook signature');
}

$client = new RemesitaClient([
    'apiKey' => getenv('REMESITA_API_KEY'),
    'apiSecret' => getenv('REMESITA_API_SECRET'),
]);

if (!empty($event['reference'])) {
    $order = $client->orders->get($event['reference']);
    // Fulfill order idempotently
}

http_response_code(200);
echo json_encode(['received' => true]);
```

</details>

<details>
<summary><strong>Python</strong></summary>

```python
import os
from remesita import RemesitaClient, WebhookSignatureError, WebhookVerifier

verifier = WebhookVerifier(os.environ["REMESITA_WEBHOOK_SECRET"], tolerance_seconds=300)
client = RemesitaClient(
    api_key=os.environ["REMESITA_API_KEY"],
    api_secret=os.environ["REMESITA_API_SECRET"],
)

def handle_webhook(raw_body: bytes, signature_header: str) -> dict:
    try:
        event = verifier.construct_event(raw_body, signature_header)
    except WebhookSignatureError:
        raise ValueError("Invalid webhook signature")

    if "reference" in event:
        order = client.orders.get(str(event["reference"]))
        # Process order idempotently
        _ = order
    return {"received": True}
```

</details>

<details>
<summary><strong>Go</strong></summary>

```go
package main

import (
	"io"
	"net/http"
	"os"

	remesita "github.com/REMEXFULAP/remesita-sdks/go"
)

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}

	verifier, _ := remesita.NewWebhookVerifier(os.Getenv("REMESITA_WEBHOOK_SECRET"))
	event, err := verifier.ConstructEvent(body, r.Header.Get("X-Remesita-Signature"))
	if err != nil {
		http.Error(w, "invalid signature", http.StatusBadRequest)
		return
	}

	_ = event["reference"] // Fulfill order idempotently
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"received":true}`))
}
```

</details>

<details>
<summary><strong>Dart</strong></summary>

```dart
import 'package:remesita_sdk/remesita_sdk.dart';

bool verifyIncomingWebhook(String rawBody, String signatureHeader, String secret) {
  return WebhookVerifier.verifySignature(
    rawBody,
    signatureHeader,
    secret,
    toleranceSeconds: 300,
  );
}
```

</details>

<details>
<summary><strong>C# (.NET 8 Minimal API)</strong></summary>

```csharp
using System.Text;
using Remesita.Sdk.Webhooks;

app.MapPost("/webhooks/remesita", async (HttpRequest request) =>
{
    using var reader = new StreamReader(request.Body, Encoding.UTF8);
    var rawBody = await reader.ReadToEndAsync();
    var signature = request.Headers["X-Remesita-Signature"].ToString();
    var secret = Environment.GetEnvironmentVariable("REMESITA_WEBHOOK_SECRET")!;

    if (!WebhookVerifier.VerifySignature(rawBody, signature, secret, toleranceSeconds: 300))
    {
        return Results.BadRequest("Invalid signature");
    }

    return Results.Ok(new { received = true });
});
```

</details>
