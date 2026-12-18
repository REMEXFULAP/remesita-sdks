# Remesita Go SDK

Official, zero-dependency Go SDK for the Remesita REST API (`Go >= 1.21`).

## Installation

```bash
go get github.com/REMEXFULAP/remesita-sdks/go
```

## Quick Start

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
		remesita.WithCredentials(
			os.Getenv("REMESITA_API_KEY"),
			os.Getenv("REMESITA_API_SECRET"),
		),
	)

	profile, err := client.Account.GetProfile(ctx)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Customer:", profile["name"])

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
}
```

## Resource Coverage (All 24 Endpoints)

- `client.Auth`: `Authenticate`, `AuthenticateWithCredentials`
- `client.Account`: `GetProfile`, `UpdateProfile`, `ListBusinesses`, `LookupUserByCode`, `GetBalance`, `GetLimits`
- `client.PaymentLinks`: `Create`, `List`, `Delete`
- `client.PaymentAuth`: `Initiate`, `InitAuthorization`, `RequestAuthorizationCode`, `ValidateAuthorization`
- `client.Orders`: `Create`, `Get`, `CalculateBudget`, `ListP2P`, `ListDeliveryZones`
- `client.Wallet`: `Get`, `ListTransactions`, `ExportTransactions`, `Transfer`, `CancelTransfer`

## Fee Calculation Helper

```go
gross, err := remesita.CalculateMerchantAmount(100.0, 3.5, 0.30) // 103.94
```

## Webhook Signature Verification

```go
verifier, err := remesita.NewWebhookVerifier(os.Getenv("REMESITA_WEBHOOK_SECRET"))
if err != nil {
	log.Fatal(err)
}

event, err := verifier.ConstructEvent(rawBody, req.Header.Get("X-Remesita-Signature"))
if err != nil {
	log.Fatal(err)
}
```

Supports both timestamped headers (`t=<ts>,v1=<hex>` over `<ts>.<rawBody>`) with replay protection and raw hex digests (`<hex>` over `<rawBody>`), using constant-time comparison (`hmac.Equal`).

## Typed Error Handling

Use `errors.As` to match typed errors (every specialized error unwraps to `*remesita.RemesitaError`):

- `*remesita.ValidationError` (`400`, `422`)
- `*remesita.AuthenticationError` (`401`)
- `*remesita.PermissionError` (`403`)
- `*remesita.KycRequiredError` (`403` with `Code == "KYC_REQUIRED"`, also matches `*remesita.PermissionError`)
- `*remesita.NotFoundError` (`404`)
- `*remesita.ConflictError` (`409`)
- `*remesita.RateLimitError` (`429`, includes `RetryAfter`)
- `*remesita.TotpRequiredError` (`511`)

## Running Tests

```bash
go vet ./... && go test -v ./...
```
