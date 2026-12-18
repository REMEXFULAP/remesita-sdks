<p>
  <a href="../README.md">← All SDKs</a> · <strong>🇺🇸 English</strong> · 🇪🇸 <a href="./README.es.md">Español</a>
</p>

# Remesita Go SDK (`github.com/REMEXFULAP/remesita-sdks/go`)

![Go](https://img.shields.io/badge/Go-%3E%3D%201.21-00ADD8?style=flat-square)
![Dependencies](https://img.shields.io/badge/Runtime%20Dependencies-Zero%20(stdlib%20only)-29E3B5?style=flat-square)

Official zero-dependency Go SDK (`Go >= 1.21`, standard library only) for the Remesita REST API.

---

## Installation

```bash
go get github.com/REMEXFULAP/remesita-sdks/go@main
```

---

## Configuration

```go
package main

import (
	"context"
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

| Functional Option | Default | Description |
| :--- | :--- | :--- |
| `WithBaseURL(baseURL)` | `https://api.remesita.com` | API base URL (trailing slashes normalized automatically). |
| `WithCredentials(apiKey, apiSecret)` | empty | Business credentials for lazy auth & automatic `401` refresh. |
| `WithAccessToken(token)` | empty | Pre-issued Bearer token (`Bearer ` prefix stripped automatically). |
| `WithTimeout(timeout)` | `30s` | HTTP request timeout. |
| `WithMaxRetries(maxRetries)` | `2` | Bounded `429` retries honoring `Retry-After`. |
| `WithHTTPClient(doer)` | `&http.Client{}` | Custom `HTTPDoer` transport for custom pools or tests. |
| `WithSleeper(sleeper)` | `DefaultSleeper` | Custom sleeper for deterministic retry tests. |
| `WithUserAgent(userAgent)` | `remesita-go-sdk` | Custom HTTP `User-Agent` header. |

---

## Integration Recipes

### 1. Account, Balances & Limits

```go
profile, err := client.Account.GetProfile(ctx)
businesses, err := client.Account.ListBusinesses(ctx)
balance, err := client.Account.GetBalance(ctx)
limits, err := client.Account.GetLimits(ctx, "en")
```

### 2. Hosted Checkout (Payment Links)

```go
amount := 49.99
link, err := client.PaymentLinks.Create(ctx, remesita.CreatePaymentLinkRequest{
	BusinessUnitID: "bu_123",
	Amount:         &amount,
	Concept:        "Order #1042",
	FeeAssumedBy:   "payer",
	IpnURL:         "https://merchant.example.com/webhooks/remesita",
	SuccessURL:     "https://merchant.example.com/checkout/success",
	CancelURL:      "https://merchant.example.com/checkout/cancel",
})
if err != nil {
	return err
}
checkoutURL := link.Link
```

### 3. Reusable 2-Step Payer Authorization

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
	Concept:                   "Subscription Renewal",
	Account:                   "+5351234567",
	Amount:                    &chargeAmount,
	PaymentAuthorizationToken: reqResp.PaymentAuthorizationToken,
})
```

### 4. Orders, Budget Quotes & Delivery Zones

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
	RecipientName:    "Ana Perez",
	RecipientPhone:   "+5351234567",
	Reference:        "ORD202612180001",
})

status, err := client.Orders.Get(ctx, "ORD202612180001")
```

### 5. Wallet Transfers with `511` TOTP Step-Up

```go
import "errors"

_, err := client.Wallet.Transfer(ctx, "uid_target", remesita.WalletTransferRequest{
	Amount: 25.00,
	Memo:   "Partner payout",
})
var totpErr *remesita.TotpRequiredError
if errors.As(err, &totpErr) {
	_, err = client.Wallet.Transfer(ctx, "uid_target", remesita.WalletTransferRequest{
		Amount:   25.00,
		Memo:     "Partner payout",
		TotpCode: "123456",
	})
}
```

### 6. Fee Calculation Helper

```go
gross, err := remesita.CalculateMerchantAmount(100.0, 3.5, 0.30) // 103.94
```

### 7. Webhook Verification & Typed Error Handling

```go
verifier, err := remesita.NewWebhookVerifier(os.Getenv("REMESITA_WEBHOOK_SECRET"))
if err != nil {
	log.Fatal(err)
}

event, err := verifier.ConstructEvent(rawBody, req.Header.Get("X-Remesita-Signature"))
if err != nil {
	http.Error(w, "invalid signature", http.StatusBadRequest)
	return
}
```

Match typed errors cleanly using `errors.As` (all unwrap to `*remesita.RemesitaError`): `*remesita.ValidationError` (`400/422`), `*remesita.AuthenticationError` (`401`), `*remesita.PermissionError` (`403`), `*remesita.KycRequiredError` (`403 KYC_REQUIRED`), `*remesita.NotFoundError` (`404`), `*remesita.ConflictError` (`409`), `*remesita.RateLimitError` (`429`), `*remesita.TotpRequiredError` (`511`), and `*remesita.WebhookSignatureError`.

---

## Complete API Reference (24 Operations)

See the [24-Endpoint Cross-SDK Matrix](../docs/en/endpoints-reference.md):

- **`client.Auth`**: `Authenticate`, `AuthenticateWithCredentials`
- **`client.Account`**: `GetProfile`, `UpdateProfile`, `ListBusinesses`, `LookupUserByCode`, `GetBalance`, `GetLimits`
- **`client.PaymentLinks`**: `Create`, `List`, `Delete`
- **`client.PaymentAuth`**: `Initiate`, `InitAuthorization`, `RequestAuthorizationCode`, `ValidateAuthorization`
- **`client.Orders`**: `Create`, `Get`, `CalculateBudget`, `ListP2P`, `ListDeliveryZones`
- **`client.Wallet`**: `Get`, `ListTransactions`, `ExportTransactions`, `Transfer`, `CancelTransfer`

---

## Running Tests

```bash
go vet ./... && go test -v ./...
```
