<div align="center">

<img src="./assets/remesita-logo.png" alt="Remesita" height="44" />

# SDKs Oficiales Multilenguaje de Remesita

**Librerías oficiales unificadas, basadas en especificación OpenAPI 3.0 y sin dependencias externas.**  
24 operaciones verificadas · Renovación automática de token · Backoff `Retry-After` · Webhooks HMAC-SHA256.

<p>
  🇺🇸 <a href="./README.md">English</a> · <strong>🇪🇸 <a href="./README.es.md">Español</a></strong>
</p>

[![CI Matrix](https://github.com/REMEXFULAP/remesita-sdks/actions/workflows/ci.yml/badge.svg)](https://github.com/REMEXFULAP/remesita-sdks/actions/workflows/ci.yml)
![OpenAPI 3.0](https://img.shields.io/badge/OpenAPI-3.0.3-20B6E0?style=flat-square)
![Languages](https://img.shields.io/badge/SDKs-6%20Lenguajes-29E3B5?style=flat-square)
![Runtime Deps](https://img.shields.io/badge/Dependencias%20de%20Runtime-Cero-0EA5E9?style=flat-square)
[![License: MIT](https://img.shields.io/badge/Licencia-MIT-slate?style=flat-square)](./LICENSE)
[![Status](https://img.shields.io/badge/Estado%20API-Operativo-29E3B5?style=flat-square)](https://status.remesita.com/status/remesita)

<p>
  <a href="https://remesita.com/api-docs">Portal de Desarrolladores</a> ·
  <a href="https://remesita.com/business/developer">Credenciales API</a> ·
  <a href="./spec/openapi.json">Contrato OpenAPI 3.0</a> ·
  <a href="./docs/es/referencia-endpoints.md">Matriz de 24 Endpoints</a> ·
  <a href="https://wordpress-demo.remesita.com/">Demo Sandbox en Vivo</a>
</p>

<img src="./assets/hero-banner.png" alt="Plataforma de Desarrolladores Remesita SDKs" width="100%" />

</div>

---

## Elige tu SDK

Cada SDK de este monorepo implementa los **24 endpoints públicos de la API de Remesita** sin dependencias de terceros en tiempo de ejecución, con manejo tipado de errores y verificación criptográfica HMAC-SHA256 para webhooks.

| Lenguaje | Paquete / Módulo | Requisito de Runtime | Instalación desde GitHub / Monorepo | Documentación |
| :--- | :--- | :--- | :--- | :--- |
| **PHP** | `remexfulap/remesita-sdk` | `PHP >= 7.4` (`ext-curl`, `ext-json`) | Repositorio VCS / ruta local → [`php/`](./php) | [🇪🇸 Español](./php/README.es.md) · [🇺🇸 English](./php/README.md) |
| **TypeScript / Node** | `@remesita/sdk` | `Node.js >= 18` (`fetch`) | `npm install "git+https://github.com/REMEXFULAP/remesita-sdks.git#path:typescript"` *(o `./typescript`)* | [🇪🇸 Español](./typescript/README.es.md) · [🇺🇸 English](./typescript/README.md) |
| **Python** | `remesita-sdk` | `Python >= 3.9` (solo stdlib) | `pip install "git+https://github.com/REMEXFULAP/remesita-sdks.git#subdirectory=python"` | [🇪🇸 Español](./python/README.es.md) · [🇺🇸 English](./python/README.md) |
| **Go** | `github.com/REMEXFULAP/remesita-sdks/go` | `Go >= 1.21` (solo stdlib) | `go get github.com/REMEXFULAP/remesita-sdks/go@main` | [🇪🇸 Español](./go/README.es.md) · [🇺🇸 English](./go/README.md) |
| **Dart / Flutter** | `remesita_sdk` | `Dart >= 3.2` (solo stdlib) | Dependencia Git en `pubspec.yaml` → `path: dart` | [🇪🇸 Español](./dart/README.es.md) · [🇺🇸 English](./dart/README.md) |
| **C# / .NET** | `Remesita.Sdk` | `.NET >= 8.0` (solo stdlib) | Referencia a proyecto → `csharp/src/Remesita.Sdk/Remesita.Sdk.csproj` | [🇪🇸 Español](./csharp/README.es.md) · [🇺🇸 English](./csharp/README.md) |

---

## Arquitectura Basada en Especificación

<p align="center">
  <img src="./assets/architecture-es.svg" alt="Arquitectura Spec-First de Remesita SDKs" width="100%" />
</p>

Todos los SDKs se validan de forma continua en GitHub Actions contra [`spec/openapi.json`](./spec/openapi.json) y los vectores compartidos en [`spec/fixtures/contract-vectors.json`](./spec/fixtures/contract-vectors.json):

| Garantía | Comportamiento Uniforme en los 6 SDKs |
| :--- | :--- |
| **URL Base Canónica** | Apunta por defecto a `https://api.remesita.com` (nunca al dominio web) y normaliza barras finales. |
| **Normalización de Bearer** | Elimina automáticamente prefijos duplicados `Bearer ` devueltos por `POST /rest/v1/auth` para enviar un encabezado limpio `Authorization: Bearer <token>`. |
| **Autenticación Perezosa y Refresh `401`** | Autentica automáticamente en la primera petición si se configuran `apiKey` + `apiSecret`, y renueva el token una vez ante HTTP `401`. |
| **Backoff en `429`** | Reintenta peticiones limitadas por tasa respetando `Retry-After` con temporizador inyectable para pruebas deterministas. |
| **Errores Tipados y Soft-200** | Convierte códigos `400/422`, `401`, `403`, `403 KYC_REQUIRED`, `404`, `409`, `429`, `511` y respuestas `200 { "success": false }` en excepciones tipadas. |
| **Webhooks HMAC-SHA256** | Valida en tiempo constante tanto firmas con marca de tiempo (`t=<ts>,v1=<hex>`) con tolerancia anti-replay como firmas hexadecimales directas. |

---

## Inicio Rápido en 5 Minutos

Configura tus credenciales de servidor desde [Configuración de Desarrollador en Remesita Business](https://remesita.com/business/developer):

```bash
export REMESITA_API_KEY="tu_api_key"
export REMESITA_API_SECRET="tu_api_secret"
export REMESITA_WEBHOOK_SECRET="whsec_tu_secreto"
```

> [!CAUTION]
> **Mantén las credenciales exclusivamente en el servidor.** Nunca incluyas `REMESITA_API_KEY`, `REMESITA_API_SECRET` ni secretos de webhook en JavaScript del navegador, aplicaciones móviles o repositorios públicos.

<details open>
<summary><strong>PHP (&gt;= 7.4)</strong> — Inicializar cliente, crear enlace de pago y verificar webhook</summary>

```php
<?php

use Remesita\RemesitaClient;
use Remesita\Webhooks\WebhookVerifier;

$client = new RemesitaClient([
    'apiKey' => getenv('REMESITA_API_KEY'),
    'apiSecret' => getenv('REMESITA_API_SECRET'),
]);

// 1. Consultar perfil y saldo consolidado
$profile = $client->account->me();
$balance = $client->account->balance();

// 2. Crear un enlace de pago en el checkout alojado
$link = $client->paymentLinks->create([
    'businessUnitId' => 'bu_123',
    'amount' => 49.99,
    'concept' => 'Orden #1042',
    'feeAssumedBy' => 'payer',
    'ipnUrl' => 'https://comercio.ejemplo.com/webhooks/remesita',
    'successUrl' => 'https://comercio.ejemplo.com/checkout/exito',
    'cancelUrl' => 'https://comercio.ejemplo.com/checkout/cancelado',
]);

// 3. Verificar la firma del webhook recibido en tu controlador IPN
$rawBody = file_get_contents('php://input');
$signature = $_SERVER['HTTP_X_REMESITA_SIGNATURE'] ?? '';

if (!WebhookVerifier::verifySignature($rawBody, $signature, getenv('REMESITA_WEBHOOK_SECRET'))) {
    http_response_code(400);
    exit('Firma inválida');
}
```

</details>

<details open>
<summary><strong>TypeScript / Node.js (&gt;= 18)</strong> — Inicializar cliente, crear enlace de pago y verificar webhook</summary>

```ts
import { RemesitaClient, verifySignature } from '@remesita/sdk';

const client = new RemesitaClient({
  apiKey: process.env.REMESITA_API_KEY,
  apiSecret: process.env.REMESITA_API_SECRET,
});

// 1. Consultar perfil y saldo consolidado
const profile = await client.account.me();
const balance = await client.account.balance();

// 2. Crear un enlace de pago en el checkout alojado
const link = await client.paymentLinks.create({
  businessUnitId: 'bu_123',
  amount: 49.99,
  concept: 'Orden #1042',
  feeAssumedBy: 'payer',
  ipnUrl: 'https://comercio.ejemplo.com/webhooks/remesita',
  successUrl: 'https://comercio.ejemplo.com/checkout/exito',
  cancelUrl: 'https://comercio.ejemplo.com/checkout/cancelado',
});

// 3. Verificar firma sobre los bytes crudos del cuerpo HTTP
const isValid = verifySignature(
  rawBody,
  req.headers['x-remesita-signature'] as string,
  process.env.REMESITA_WEBHOOK_SECRET!,
);
```

</details>

<details>
<summary><strong>Python (&gt;= 3.9)</strong> — Inicializar cliente, crear enlace de pago y verificar webhook</summary>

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
    "Orden #1042",
    business_unit_id="bu_123",
    amount=49.99,
    fee_assumed_by="payer",
    ipn_url="https://comercio.ejemplo.com/webhooks/remesita",
)

verifier = WebhookVerifier(os.environ["REMESITA_WEBHOOK_SECRET"])
event = verifier.construct_event(raw_body, request_headers["X-Remesita-Signature"])
```

</details>

<details>
<summary><strong>Go (&gt;= 1.21)</strong> — Inicializar cliente, crear enlace de pago y verificar webhook</summary>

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
		Concept:        "Orden #1042",
		FeeAssumedBy:   "payer",
		IpnURL:         "https://comercio.ejemplo.com/webhooks/remesita",
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("URL de Checkout:", link.Link)

	verifier, _ := remesita.NewWebhookVerifier(os.Getenv("REMESITA_WEBHOOK_SECRET"))
	_ = verifier
}
```

</details>

<details>
<summary><strong>Dart (&gt;= 3.2)</strong> — Inicializar cliente, crear enlace de pago y verificar webhook</summary>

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
      concept: 'Orden #1042',
      businessUnitId: 'bu_123',
      amount: 49.99,
      feeAssumedBy: 'payer',
      ipnUrl: 'https://comercio.ejemplo.com/webhooks/remesita',
    );
    print('${profile['email']} -> ${link['link']}');
  } finally {
    client.close();
  }
}
```

</details>

<details>
<summary><strong>C# / .NET 8</strong> — Inicializar cliente, crear enlace de pago y verificar webhook</summary>

```csharp
using Remesita.Sdk;
using Remesita.Sdk.Webhooks;

using var client = new RemesitaClient(
    apiKey: Environment.GetEnvironmentVariable("REMESITA_API_KEY"),
    apiSecret: Environment.GetEnvironmentVariable("REMESITA_API_SECRET"));

var profile = await client.Account.GetProfileAsync();
var link = await client.PaymentLinks.CreateAsync(
    concept: "Orden #1042",
    businessUnitId: "bu_123",
    amount: 49.99m,
    feeAssumedBy: "payer",
    ipnUrl: "https://comercio.ejemplo.com/webhooks/remesita");

bool valid = WebhookVerifier.VerifySignature(
    rawBody,
    signatureHeader,
    Environment.GetEnvironmentVariable("REMESITA_WEBHOOK_SECRET")!,
    toleranceSeconds: 300);
```

</details>

---

## Flujos Principales de Integración

### Checkout Alojado y Verificación de Webhooks

<p align="center">
  <img src="./assets/payment-flow-es.svg" alt="Flujo de Checkout y Webhooks de Remesita" width="100%" />
</p>

### Autenticación y Recuperación Automática Ante `401`

```mermaid
sequenceDiagram
    autonumber
    participant App as Backend del Comercio
    participant SDK as SDK Remesita
    participant API as API Remesita

    App->>SDK: client.account.balance()
    SDK->>API: POST /rest/v1/auth { api_key, api_secret }
    API-->>SDK: 200 { accessToken: "Bearer ..." }
    Note over SDK: Limpia prefijos "Bearer " duplicados
    SDK->>API: GET /rest/v1/balance (Authorization: Bearer <token>)
    alt Token expirado durante la sesión
        API-->>SDK: 401 Unauthorized
        SDK->>API: POST /rest/v1/auth (renovación automática)
        API-->>SDK: 200 { accessToken: "<nuevo>" }
        SDK->>API: GET /rest/v1/balance (reintento único)
    end
    API-->>SDK: 200 JSON con saldo disponible
    SDK-->>App: Respuesta tipada
```

### Autorización Reutilizable en 2 Pasos y Step-Up TOTP (`511`)

<details>
<summary>Ver diagramas de secuencia para Autorización de Pagos y Transferencias Wallet con TOTP</summary>

```mermaid
sequenceDiagram
    autonumber
    participant Backend as Backend del Comercio
    participant API as API Remesita
    participant Payer as Canal del Pagador (Email / SMS / Telegram / Push)

    Backend->>API: POST /rest/v1/payment/authorization/init
    API-->>Backend: { status, options, paymentSession }
    Backend->>API: POST /rest/v1/payment/authorization/request { paymentSession, channel }
    API->>Payer: Envía código de verificación de un solo uso
    API-->>Backend: { status, paymentSession, paymentAuthorizationToken }
    Backend->>API: POST /rest/v1/payment/authorization/validate { paymentSession, paymentAuthorizationToken, code }
    API-->>Backend: Autorización aprobada (token activo)
    Backend->>API: POST /rest/v1/payment/initiate { paymentAuthorizationToken, amount, concept }
    API-->>Backend: Resultado de pago autorizado
```

```mermaid
sequenceDiagram
    autonumber
    participant Backend as Backend del Comercio
    participant API as API Remesita

    Backend->>API: POST /rest/v1/wallet/transfer/{uid} { amount, memo }
    API-->>Backend: 511 TotpRequiredError (Requiere verificación TOTP)
    Backend->>API: POST /rest/v1/wallet/transfer/{uid} + x-totp-code: "123456"
    API-->>Backend: 200 Transferencia procesada o en cola
```

</details>

---

## Cobertura de los 24 Endpoints

| Recurso | Operaciones | Casos de Uso Principales |
| :--- | :---: | :--- |
| **`auth`** | 1 | Intercambiar `api_key` + `api_secret` por un Bearer JWT temporal (`POST /rest/v1/auth`). |
| **`account`** | 6 | Leer y actualizar perfil, listar unidades de negocio, buscar código de referido, saldo y límites de nivel. |
| **`paymentLinks`** | 3 | Crear URLs de checkout alojado, paginar enlaces existentes y eliminar enlaces sin uso. |
| **`paymentAuth`** | 4 | Iniciar cobros directos (normaliza `feeAssumedBy` automáticamente) y ejecutar autorización 2FA de pagadores. |
| **`orders`** | 5 | Crear órdenes (`PUT /rest/v1/operation/order`), consultar estado por referencia, cotizar presupuestos, P2P y zonas de entrega. |
| **`wallet`** | 5 | Resumen de wallet, historial paginado, exportación de movimientos, transferencias P2P/C2C (`x-totp-code`) y cancelación. |

Consulta el mapeo exacto método por método en la **[Matriz de Referencia de 24 Endpoints](./docs/es/referencia-endpoints.md)**.

---

## Manejo de Errores y Contrato de Seguridad

| Estado HTTP / Código | Excepción / Error en el SDK | Acción Recomendada |
| :--- | :--- | :--- |
| `400` / `422` | `ValidationException` / `ValidationError` | Inspeccionar los campos inválidos y corregir los parámetros antes de reintentar. |
| `401` | `AuthenticationException` / `AuthenticationError` | El SDK reintenta una vez con auth nueva; si persiste, validar `apiKey` y `apiSecret`. |
| `403` (`KYC_REQUIRED`) | `KycRequiredException` / `KycRequiredError` | Indicar al titular que complete la verificación de identidad (KYC) en Remesita. |
| `403` | `PermissionException` / `PermissionError` | Verificar titularidad de la unidad de negocio y permisos de la credencial. |
| `404` | `NotFoundException` / `NotFoundError` | El recurso o referencia de orden no existe o pertenece a otra cuenta. |
| `409` | `ConflictException` / `ConflictError` | Gestionar conflicto de estado o referencia de idempotencia duplicada. |
| `429` | `RateLimitException` / `RateLimitError` | El SDK aplica espera automática respetando `Retry-After` hasta `maxRetries`. |
| `511` | `TotpRequiredException` / `TotpRequiredError` | Enviar código TOTP vigente (`x-totp-code`) o código de autorización de transferencia. |
| `200` (`success: false`) | `RemesitaException` / `RemesitaError` | Rechazo de negocio dentro de respuesta HTTP 200; tratar siempre como error. |

---

## Guías Detalladas de Integración

| Guía | Español | English |
| :--- | :--- | :--- |
| **Autenticación, Secretos y Límites de Tasa** | [Guía de Autenticación y Seguridad](./docs/es/autenticacion-y-seguridad.md) | [Authentication & Security Guide](./docs/en/authentication-and-security.md) |
| **Flujos de Pago y Verificación de Webhooks** | [Guía de Webhooks y Pagos](./docs/es/webhooks-y-pagos.md) | [Webhooks & Payments Guide](./docs/en/webhooks-and-payments.md) |
| **Matriz Completa por Lenguaje (24 APIs)** | [Referencia de 24 Endpoints](./docs/es/referencia-endpoints.md) | [24-Endpoint Reference](./docs/en/endpoints-reference.md) |
| **Contrato OpenAPI 3.0 y Vectores** | [`spec/openapi.json`](./spec/openapi.json) · [`contract-vectors.json`](./spec/fixtures/contract-vectors.json) | [`spec/openapi.json`](./spec/openapi.json) · [`contract-vectors.json`](./spec/fixtures/contract-vectors.json) |

---

## Uso con Agentes de Programación IA

Comparte estos archivos canónicos con tu agente (`Claude Code`, `Cursor`, `Antigravity`, `Copilot`) al integrar Remesita:

- **Contrato OpenAPI Oficial**: [`spec/openapi.json`](./spec/openapi.json)
- **Portal Interactivo y Exportación `llms.txt`**: [`https://remesita.com/api-docs`](https://remesita.com/api-docs)
- **Vectores de Prueba Criptográficos**: [`spec/fixtures/contract-vectors.json`](./spec/fixtures/contract-vectors.json)

---

## Pruebas Locales por Lenguaje

Cada SDK ejecuta pruebas unitarias offline contra los vectores compartidos sin requerir credenciales activas:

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

## Licencia

Distribuido bajo la licencia [MIT](./LICENSE).
