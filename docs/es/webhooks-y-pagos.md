<p>
  <a href="../../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="../en/webhooks-and-payments.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# Checkout Alojado, Autorización en 2 Pasos y Webhooks

Elige el flujo de cobro adecuado para tu aplicación y valida de forma segura cada notificación IPN usando los bytes crudos de la petición.

<p align="center">
  <img src="../../assets/payment-flow-es.svg" alt="Ciclo de Vida de Checkout y Webhooks Remesita" width="100%" />
</p>

---

## 1. Elección del Flujo de Pago

| Flujo | Recomendado Para | Endpoints Principales |
| :--- | :--- | :--- |
| **Checkout Alojado (Enlaces de Pago)** | Tiendas e-commerce, facturas, botones de pago | `POST /rest/v1/payment-link` → redirigir al cliente a `link` |
| **Autorización Reutilizable en 2 Pasos** | Cobros recurrentes, suscripciones, checkout propio | `POST /rest/v1/payment/authorization/init` → `request` → `validate` → `POST /rest/v1/payment/initiate` |

> [!TIP]
> **Normalización automática de `feeAssumedBy`:** Los 6 SDKs normalizan las respuestas de `POST /rest/v1/payment/initiate`, leyendo tanto `feeAssumedBy` como el alias legado `feeAassumedBy`.

---

## 2. Formato de Firma en Webhooks

Remesita firma las notificaciones IPN con **HMAC-SHA256**:

| Formato de Encabezado | Contenido Firmado | Protección Anti-Replay |
| :--- | :--- | :--- |
| **`t=<unix_ts>,v1=<hex_sig>`** *(recomendado)* | `<unix_ts>.<raw_body>` | Aplica `toleranceSeconds` (por defecto `300s`). Rechaza marcas de tiempo expiradas o futuras y soporta múltiples firmas `v1=` para rotación de secretos sin cortes. |
| **`<raw_hex_sig>`** *(legado)* | `<raw_body>` | Validado en tiempo constante (`hash_equals` / `timingSafeEqual` / `hmac.compare_digest`). |

> [!CAUTION]
> **Calcula la firma siempre sobre los bytes crudos del HTTP body.** No vuelvas a serializar un JSON parseado (`JSON.stringify`), porque cambios en espacios o en el orden de claves invalidan el HMAC.

---

## 3. Manejadores de Webhook Listos para Producción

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
      return res.status(400).send('Firma inválida');
    }

    const event = verifier.constructEvent(rawBody, sig);
    if (typeof event.reference === 'string') {
      const order = await remesita.orders.get(event.reference);
      // Acreditar orden de forma idempotente usando event.reference
      console.log('Orden verificada:', order);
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
    exit('Firma de webhook inválida');
}

$client = new RemesitaClient([
    'apiKey' => getenv('REMESITA_API_KEY'),
    'apiSecret' => getenv('REMESITA_API_SECRET'),
]);

if (!empty($event['reference'])) {
    $order = $client->orders->get($event['reference']);
    // Acreditar la orden con idempotencia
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
        raise ValueError("Firma de webhook inválida")

    if "reference" in event:
        order = client.orders.get(str(event["reference"]))
        # Procesar la orden con idempotencia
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
		http.Error(w, "cuerpo ilegible", http.StatusBadRequest)
		return
	}

	verifier, _ := remesita.NewWebhookVerifier(os.Getenv("REMESITA_WEBHOOK_SECRET"))
	event, err := verifier.ConstructEvent(body, r.Header.Get("X-Remesita-Signature"))
	if err != nil {
		http.Error(w, "firma inválida", http.StatusBadRequest)
		return
	}

	_ = event["reference"] // Acreditar orden con idempotencia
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
        return Results.BadRequest("Firma inválida");
    }

    return Results.Ok(new { received = true });
});
```

</details>
