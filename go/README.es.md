<p>
  <a href="../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="./README.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# SDK Oficial de Remesita para Go (`github.com/REMEXFULAP/remesita-sdks/go`)

![Go](https://img.shields.io/badge/Go-%3E%3D%201.21-00ADD8?style=flat-square)
![Dependencias](https://img.shields.io/badge/Dependencias%20de%20Runtime-Cero%20(solo%20stdlib)-29E3B5?style=flat-square)

SDK oficial sin dependencias externas para la API REST de Remesita (`Go >= 1.21`, usando únicamente la biblioteca estándar).

---

## Instalación

```bash
go get github.com/REMEXFULAP/remesita-sdks/go@main
```

---

## Configuración

```go
package main

import (
	"os"
	"time"

	remesita "github.com/REMEXFULAP/remesita-sdks/go"
)

func newClient() *remesita.Client {
	return remesita.NewClient(
		remesita.WithCredentials(
			os.Getenv("REMESITA_API_KEY"),
			os.Getenv("REMESITA_API_SECRET"),
		),
		remesita.WithTimeout(30*time.Second),
		remesita.WithMaxRetries(2),
	)
}
```

| Opción Funcional | Valor por Defecto | Descripción |
| :--- | :--- | :--- |
| `WithBaseURL(baseURL)` | `https://api.remesita.com` | URL base de la API (normaliza barras finales). |
| `WithCredentials(apiKey, apiSecret)` | vacío | Credenciales para auth perezosa y renovación automática ante `401`. |
| `WithAccessToken(token)` | vacío | Token Bearer preemitido (limpia prefijos `Bearer ` duplicados). |
| `WithTimeout(timeout)` | `30s` | Tiempo máximo por petición HTTP. |
| `WithMaxRetries(maxRetries)` | `2` | Reintentos acotados ante HTTP `429` respetando `Retry-After`. |
| `WithHTTPClient(doer)` | `&http.Client{}` | Cliente `HTTPDoer` personalizado o mock para pruebas. |
| `WithSleeper(sleeper)` | `DefaultSleeper` | Temporizador de espera inyectable para pruebas unitarias. |
| `WithUserAgent(userAgent)` | `remesita-go-sdk` | Encabezado `User-Agent` personalizado. |

---

## Ejemplos de Integración

### 1. Cuenta, Saldos y Límites

```go
profile, err := client.Account.GetProfile(ctx)
businesses, err := client.Account.ListBusinesses(ctx)
balance, err := client.Account.GetBalance(ctx)
limits, err := client.Account.GetLimits(ctx, "es")
```

### 2. Checkout Alojado (Enlaces de Pago)

```go
amount := 49.99
link, err := client.PaymentLinks.Create(ctx, remesita.CreatePaymentLinkRequest{
	BusinessUnitID: "bu_123",
	Amount:         &amount,
	Concept:        "Orden #1042",
	FeeAssumedBy:   "payer",
	IpnURL:         "https://comercio.ejemplo.com/webhooks/remesita",
	SuccessURL:     "https://comercio.ejemplo.com/checkout/exito",
	CancelURL:      "https://comercio.ejemplo.com/checkout/cancelado",
})
if err != nil {
	return err
}
checkoutURL := link.Link
```

### 3. Autorización Reutilizable en 2 Pasos

```go
initResp, err := client.PaymentAuth.InitAuthorization(ctx, remesita.InitAuthorizationRequest{
	BusinessUnitID: "bu_123",
	Account:        "+5351234567",
	FeeAssumedBy:   "collector",
})

reqResp, err := client.PaymentAuth.RequestAuthorizationCode(ctx, remesita.RequestAuthorizationCodeRequest{
	PaymentSession: initResp.PaymentSession,
	Channel:        "whatsapp",
})

_, err = client.PaymentAuth.ValidateAuthorization(ctx, remesita.ValidateAuthorizationRequest{
	PaymentSession:            initResp.PaymentSession,
	PaymentAuthorizationToken: reqResp.PaymentAuthorizationToken,
	Code:                      "654321",
})

chargeAmount := 25.00
charge, err := client.PaymentAuth.Initiate(ctx, remesita.InitiatePaymentRequest{
	BusinessUnitID:            "bu_123",
	Concept:                   "Renovación de suscripción",
	Account:                   "+5351234567",
	Amount:                    &chargeAmount,
	PaymentAuthorizationToken: reqResp.PaymentAuthorizationToken,
})
```

### 4. Órdenes, Presupuestos y Zonas de Entrega

```go
quote, err := client.Orders.CalculateBudget(ctx, remesita.CalculateBudgetRequest{
	SKU:             "CASH_CUP",
	RecipientAmount: 5000,
	RecipientISO:    "CU",
})

zones, err := client.Orders.ListDeliveryZones(ctx, "CU", &remesita.ListDeliveryZonesOptions{
	Currency: "USD",
})

order, err := client.Orders.Create(ctx, remesita.CreateOrderRequest{
	BusinessUnitID:   "bu_123",
	SKU:              "CASH_CUP",
	RecipientAmount:  100.00,
	RecipientAccount: "9200000000000000",
	RecipientName:    "Ana Pérez",
	RecipientPhone:   "+5351234567",
	Reference:        "ORD202612180001",
})

status, err := client.Orders.Get(ctx, "ORD202612180001")
```

### 5. Transferencias Wallet con Verificación TOTP (`511`)

```go
import "errors"

_, err := client.Wallet.Transfer(ctx, "uid_destino", remesita.WalletTransferRequest{
	Amount: 25.00,
	Memo:   "Pago asociado",
})
var totpErr *remesita.TotpRequiredError
if errors.As(err, &totpErr) {
	_, err = client.Wallet.Transfer(ctx, "uid_destino", remesita.WalletTransferRequest{
		Amount:   25.00,
		Memo:     "Pago asociado",
		TotpCode: "123456",
	})
}
```

### 6. Cálculo Local de Comisiones

```go
gross, err := remesita.CalculateMerchantAmount(100.0, 3.5, 0.30) // 103.94
```

### 7. Verificación de Webhooks y Errores Tipados

```go
verifier, err := remesita.NewWebhookVerifier(os.Getenv("REMESITA_WEBHOOK_SECRET"))
if err != nil {
	log.Fatal(err)
}

event, err := verifier.ConstructEvent(rawBody, req.Header.Get("X-Remesita-Signature"))
if err != nil {
	http.Error(w, "firma inválida", http.StatusBadRequest)
	return
}
```

Inspecciona los errores tipados mediante `errors.As` (todos envuelven `*remesita.RemesitaError`): `*remesita.ValidationError` (`400/422`), `*remesita.AuthenticationError` (`401`), `*remesita.PermissionError` (`403`), `*remesita.KycRequiredError` (`403 KYC_REQUIRED`), `*remesita.NotFoundError` (`404`), `*remesita.ConflictError` (`409`), `*remesita.RateLimitError` (`429`), `*remesita.TotpRequiredError` (`511`) y `*remesita.WebhookSignatureError`.

---

## Cobertura Completa (24 Operaciones)

Consulta la [Matriz de Referencia por Lenguaje](../docs/es/referencia-endpoints.md):

- **`client.Auth`**: `Authenticate`, `AuthenticateWithCredentials`
- **`client.Account`**: `GetProfile`, `UpdateProfile`, `ListBusinesses`, `LookupUserByCode`, `GetBalance`, `GetLimits`
- **`client.PaymentLinks`**: `Create`, `List`, `Delete`
- **`client.PaymentAuth`**: `Initiate`, `InitAuthorization`, `RequestAuthorizationCode`, `ValidateAuthorization`
- **`client.Orders`**: `Create`, `Get`, `CalculateBudget`, `ListP2P`, `ListDeliveryZones`
- **`client.Wallet`**: `Get`, `ListTransactions`, `ExportTransactions`, `Transfer`, `CancelTransfer`

---

## Pruebas

```bash
go vet ./... && go test -v ./...
```
