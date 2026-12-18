package remesita_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	remesita "github.com/REMEXFULAP/remesita-sdks/go"
)

type contractVectors struct {
	AuthPrefixedToken struct {
		ServerAccessToken string `json:"serverAccessToken"`
		ExpectedHeader    string `json:"expectedHeader"`
		RawToken          string `json:"rawToken"`
	} `json:"auth_prefixed_token"`
	WebhookHMAC struct {
		Secret         string `json:"secret"`
		Timestamp      int64  `json:"timestamp"`
		Payload        string `json:"payload"`
		RawHex         string `json:"rawHex"`
		StampedHex     string `json:"stampedHex"`
		ExpectedHeader string `json:"expectedHeader"`
	} `json:"webhook_hmac"`
	Endpoints []struct {
		Resource string `json:"resource"`
		Method   string `json:"method"`
		Path     string `json:"path"`
	} `json:"endpoints"`
}

func loadContractVectors(t *testing.T) contractVectors {
	t.Helper()
	path := filepath.Join("..", "spec", "fixtures", "contract-vectors.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read contract vectors: %v", err)
	}
	var v contractVectors
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("failed to parse contract vectors: %v", err)
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func TestBaseURLDefaultsAndTrailingSlash(t *testing.T) {
	c1 := remesita.NewClient(remesita.WithAccessToken("tok"))
	if c1.BaseURL() != "https://api.remesita.com" {
		t.Fatalf("expected default base URL https://api.remesita.com, got %q", c1.BaseURL())
	}

	c2 := remesita.NewClient(
		remesita.WithAccessToken("tok"),
		remesita.WithBaseURL("https://sandbox.remesita.com///"),
	)
	if c2.BaseURL() != "https://sandbox.remesita.com" {
		t.Fatalf("expected stripped base URL, got %q", c2.BaseURL())
	}
}

func TestBearerNormalizationAndAuthPrefixedVector(t *testing.T) {
	vectors := loadContractVectors(t)
	vec := vectors.AuthPrefixedToken

	if got := remesita.NormalizeBearerToken(vec.ServerAccessToken); got != vec.RawToken {
		t.Fatalf("expected raw token %q, got %q", vec.RawToken, got)
	}
	if got := remesita.NormalizeBearerToken("bearer  " + vec.RawToken + " "); got != vec.RawToken {
		t.Fatalf("expected normalized token %q, got %q", vec.RawToken, got)
	}
	if got := remesita.NormalizeBearerToken("Bearer Bearer " + vec.RawToken); got != vec.RawToken {
		t.Fatalf("expected deduplicated token %q, got %q", vec.RawToken, got)
	}

	var authHeaders []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/v1/auth" {
			authHeaders = append(authHeaders, r.Header.Get("Authorization"))
			writeJSON(w, http.StatusOK, map[string]any{"accessToken": vec.ServerAccessToken})
			return
		}
		authHeaders = append(authHeaders, r.Header.Get("Authorization"))
		writeJSON(w, http.StatusOK, map[string]any{"available": 100})
	}))
	defer srv.Close()

	client := remesita.NewClient(
		remesita.WithBaseURL(srv.URL),
		remesita.WithCredentials("rk_test", "rs_test"),
	)
	if _, err := client.Account.GetBalance(context.Background()); err != nil {
		t.Fatalf("GetBalance failed: %v", err)
	}
	if client.AccessToken() != vec.RawToken {
		t.Fatalf("expected stored raw token %q, got %q", vec.RawToken, client.AccessToken())
	}
	if len(authHeaders) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(authHeaders))
	}
	if authHeaders[0] != "" {
		t.Fatalf("expected no Authorization header on /rest/v1/auth, got %q", authHeaders[0])
	}
	if authHeaders[1] != vec.ExpectedHeader {
		t.Fatalf("expected Authorization header %q, got %q", vec.ExpectedHeader, authHeaders[1])
	}

	client2 := remesita.NewClient(
		remesita.WithBaseURL(srv.URL),
		remesita.WithAccessToken(vec.ServerAccessToken),
	)
	if _, err := client2.Account.GetProfile(context.Background()); err != nil {
		t.Fatalf("GetProfile failed: %v", err)
	}
	if authHeaders[2] != vec.ExpectedHeader {
		t.Fatalf("expected Authorization header %q, got %q", vec.ExpectedHeader, authHeaders[2])
	}
}

func TestAll24OperationsMatchContractVectors(t *testing.T) {
	vectors := loadContractVectors(t)
	type callRecord struct {
		method string
		path   string
	}
	var calls []callRecord

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, callRecord{method: r.Method, path: r.URL.Path})
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/rest/v1/auth":
			writeJSON(w, http.StatusOK, map[string]any{"accessToken": "Bearer tok_all"})
		case r.Method == http.MethodGet && r.URL.Path == "/rest/v1/business":
			writeJSON(w, http.StatusOK, []map[string]any{{"id": "bu_1", "name": "Demo"}})
		case r.Method == http.MethodGet && r.URL.Path == "/rest/v1/payment/bu_1/links":
			writeJSON(w, http.StatusOK, []map[string]any{{"id": "lnk_1"}})
		case r.Method == http.MethodPost && r.URL.Path == "/rest/v1/payment/authorization/init":
			writeJSON(w, http.StatusNonAuthoritativeInfo, map[string]any{
				"status":         "2fa_required",
				"options":        []string{"sms"},
				"paymentSession": "ps_1",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/rest/v1/operation/delivery-zone/CU":
			writeJSON(w, http.StatusOK, []map[string]any{{"id": 1, "city": "Havana"}})
		case r.Method == http.MethodPost && r.URL.Path == "/rest/v1/wallet/transfer/usr_99":
			if r.Header.Get("x-totp-code") != "123456" {
				t.Fatalf("missing x-totp-code header, got %q", r.Header.Get("x-totp-code"))
			}
			if r.Header.Get("x-totp-seed") != "seed_abc" {
				t.Fatalf("missing x-totp-seed header, got %q", r.Header.Get("x-totp-seed"))
			}
			if r.Header.Get("x-transfer-autorization-code") != "auth_xyz" {
				t.Fatalf("missing x-transfer-autorization-code header, got %q", r.Header.Get("x-transfer-autorization-code"))
			}
			writeJSON(w, http.StatusOK, map[string]any{"status": "completed"})
		default:
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	client := remesita.NewClient(
		remesita.WithBaseURL(srv.URL),
		remesita.WithCredentials("rk", "rs"),
	)

	// 1. Auth (1)
	if _, err := client.Auth.Authenticate(ctx); err != nil {
		t.Fatalf("Auth.Authenticate: %v", err)
	}
	// 2. Account (6)
	if _, err := client.Account.GetProfile(ctx); err != nil {
		t.Fatalf("Account.GetProfile: %v", err)
	}
	if _, err := client.Account.UpdateProfile(ctx, remesita.UpdateProfileRequest{Name: "Jane", Gender: "F"}); err != nil {
		t.Fatalf("Account.UpdateProfile: %v", err)
	}
	if _, err := client.Account.ListBusinesses(ctx); err != nil {
		t.Fatalf("Account.ListBusinesses: %v", err)
	}
	if _, err := client.Account.LookupUserByCode(ctx, "REF123"); err != nil {
		t.Fatalf("Account.LookupUserByCode: %v", err)
	}
	if _, err := client.Account.GetBalance(ctx); err != nil {
		t.Fatalf("Account.GetBalance: %v", err)
	}
	if _, err := client.Account.GetLimits(ctx, "en"); err != nil {
		t.Fatalf("Account.GetLimits: %v", err)
	}
	// 3. PaymentLinks (3)
	amt := 25.0
	if _, err := client.PaymentLinks.Create(ctx, remesita.CreatePaymentLinkRequest{
		BusinessUnitID: "bu_1",
		Amount:         &amt,
		Concept:        "Order #1",
		FeeAssumedBy:   "payer",
	}); err != nil {
		t.Fatalf("PaymentLinks.Create: %v", err)
	}
	if _, err := client.PaymentLinks.List(ctx, "bu_1", &remesita.ListPaymentLinksOptions{Page: 1, PageSize: 10}); err != nil {
		t.Fatalf("PaymentLinks.List: %v", err)
	}
	if _, err := client.PaymentLinks.Delete(ctx, "bu_1", "lnk_1"); err != nil {
		t.Fatalf("PaymentLinks.Delete: %v", err)
	}
	// 4. PaymentAuth (4)
	if _, err := client.PaymentAuth.Initiate(ctx, remesita.InitiatePaymentRequest{
		BusinessUnitID: "bu_1",
		Amount:         &amt,
		Concept:        "Direct charge",
		Account:        "WALLET_1",
	}); err != nil {
		t.Fatalf("PaymentAuth.Initiate: %v", err)
	}
	initAuthResp, err := client.PaymentAuth.InitAuthorization(ctx, remesita.InitAuthorizationRequest{
		BusinessUnitID: "bu_1",
		Account:        "WALLET_1",
	})
	if err != nil {
		t.Fatalf("PaymentAuth.InitAuthorization: %v", err)
	}
	if initAuthResp.PaymentSession != "ps_1" {
		t.Fatalf("expected paymentSession ps_1, got %q", initAuthResp.PaymentSession)
	}
	if _, err := client.PaymentAuth.RequestAuthorizationCode(ctx, remesita.RequestAuthorizationCodeRequest{
		PaymentSession: "ps_1",
		Channel:        "sms",
	}); err != nil {
		t.Fatalf("PaymentAuth.RequestAuthorizationCode: %v", err)
	}
	if _, err := client.PaymentAuth.ValidateAuthorization(ctx, remesita.ValidateAuthorizationRequest{
		PaymentSession:            "ps_1",
		PaymentAuthorizationToken: "pat_1",
		Code:                      "654321",
	}); err != nil {
		t.Fatalf("PaymentAuth.ValidateAuthorization: %v", err)
	}
	// 5. Orders (5)
	if _, err := client.Orders.Create(ctx, remesita.CreateOrderRequest{
		BusinessUnitID:   "bu_1",
		SKU:              "SKU_1",
		RecipientAmount:  100.0,
		RecipientAccount: "ACC_1",
		RecipientName:    "Recipient",
		RecipientPhone:   "+5355551234",
	}); err != nil {
		t.Fatalf("Orders.Create: %v", err)
	}
	if _, err := client.Orders.Get(ctx, "ORD_REF_1"); err != nil {
		t.Fatalf("Orders.Get: %v", err)
	}
	if _, err := client.Orders.CalculateBudget(ctx, remesita.CalculateBudgetRequest{
		SKU:             "SKU_1",
		RecipientAmount: 100.0,
	}); err != nil {
		t.Fatalf("Orders.CalculateBudget: %v", err)
	}
	if _, err := client.Orders.ListP2P(ctx, &remesita.ListP2POptions{Page: 1, PageSize: 20}); err != nil {
		t.Fatalf("Orders.ListP2P: %v", err)
	}
	if _, err := client.Orders.ListDeliveryZones(ctx, "CU", &remesita.ListDeliveryZonesOptions{Currency: "USD"}); err != nil {
		t.Fatalf("Orders.ListDeliveryZones: %v", err)
	}
	// 6. Wallet (5)
	if _, err := client.Wallet.Get(ctx); err != nil {
		t.Fatalf("Wallet.Get: %v", err)
	}
	if _, err := client.Wallet.ListTransactions(ctx, 1, 25, &remesita.ListWalletTransactionsOptions{Currency: "USD"}); err != nil {
		t.Fatalf("Wallet.ListTransactions: %v", err)
	}
	if _, err := client.Wallet.ExportTransactions(ctx, &remesita.ExportTransactionsRequest{Format: "csv"}); err != nil {
		t.Fatalf("Wallet.ExportTransactions: %v", err)
	}
	if _, err := client.Wallet.Transfer(ctx, "usr_99", remesita.WalletTransferRequest{
		Amount:                    15.0,
		Memo:                      "Lunch",
		TotpCode:                  "123456",
		TotpSeed:                  "seed_abc",
		TransferAuthorizationCode: "auth_xyz",
	}); err != nil {
		t.Fatalf("Wallet.Transfer: %v", err)
	}
	if _, err := client.Wallet.CancelTransfer(ctx, "tx_1"); err != nil {
		t.Fatalf("Wallet.CancelTransfer: %v", err)
	}

	if len(calls) != 24 {
		t.Fatalf("expected 24 endpoint calls, got %d", len(calls))
	}

	replacer := strings.NewReplacer(
		"{code}", "REF123",
		"{businessUnitIdOrWallet}", "bu_1",
		"{businessUnitId}", "bu_1",
		"{id}", "lnk_1",
		"{reference}", "ORD_REF_1",
		"{iso2}", "CU",
		"{pg}", "1",
		"{pgSize}", "25",
		"{uid}", "usr_99",
		"{tid}", "tx_1",
	)
	for i, ep := range vectors.Endpoints {
		expectedPath := replacer.Replace(ep.Path)
		if calls[i].method != ep.Method || calls[i].path != expectedPath {
			t.Fatalf("endpoint[%d] mismatch: got %s %s, want %s %s", i, calls[i].method, calls[i].path, ep.Method, expectedPath)
		}
	}
}

func Test401AutoRefreshRetriesOnce(t *testing.T) {
	var authCalls atomic.Int32
	var meCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/v1/auth" {
			n := authCalls.Add(1)
			if n == 1 {
				writeJSON(w, http.StatusOK, map[string]any{"accessToken": "Bearer fresh_tok_1"})
			} else {
				writeJSON(w, http.StatusOK, map[string]any{"accessToken": "Bearer fresh_tok_2"})
			}
			return
		}
		if r.URL.Path == "/rest/v1/me" {
			meCalls.Add(1)
			if r.Header.Get("Authorization") == "Bearer stale_tok" {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Token expired"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"name": "Alice"})
			return
		}
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Not found"})
	}))
	defer srv.Close()

	client := remesita.NewClient(
		remesita.WithBaseURL(srv.URL),
		remesita.WithCredentials("rk", "rs"),
		remesita.WithAccessToken("Bearer stale_tok"),
	)
	profile, err := client.Account.GetProfile(context.Background())
	if err != nil {
		t.Fatalf("expected GetProfile to succeed after 401 refresh, got %v", err)
	}
	if profile["name"] != "Alice" {
		t.Fatalf("expected Alice, got %v", profile["name"])
	}
	if authCalls.Load() != 1 || meCalls.Load() != 2 {
		t.Fatalf("expected 1 auth call and 2 /me calls, got auth=%d me=%d", authCalls.Load(), meCalls.Load())
	}
	if client.AccessToken() != "fresh_tok_1" {
		t.Fatalf("expected refreshed token fresh_tok_1, got %q", client.AccessToken())
	}

	// Persistent 401 stops after a single retry
	srvAlways401 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/v1/auth" {
			writeJSON(w, http.StatusOK, map[string]any{"accessToken": "fresh"})
			return
		}
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Still unauthorized"})
	}))
	defer srvAlways401.Close()

	failClient := remesita.NewClient(
		remesita.WithBaseURL(srvAlways401.URL),
		remesita.WithCredentials("rk", "rs"),
		remesita.WithAccessToken("stale"),
	)
	_, err = failClient.Account.GetProfile(context.Background())
	var authErr *remesita.AuthenticationError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected *AuthenticationError, got %T (%v)", err, err)
	}
}

func Test429RetryAfterBackoffAndExhaustion(t *testing.T) {
	var attempts atomic.Int32
	var sleeps []time.Duration

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n <= 2 {
			w.Header().Set("Retry-After", "2")
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "Rate limited"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"balance": 55.0})
	}))
	defer srv.Close()

	client := remesita.NewClient(
		remesita.WithBaseURL(srv.URL),
		remesita.WithAccessToken("tok"),
		remesita.WithMaxRetries(3),
		remesita.WithSleeper(func(_ context.Context, d time.Duration) error {
			sleeps = append(sleeps, d)
			return nil
		}),
	)
	res, err := client.Account.GetBalance(context.Background())
	if err != nil {
		t.Fatalf("expected retry success, got %v", err)
	}
	if res["balance"] != 55.0 {
		t.Fatalf("expected balance 55.0, got %v", res["balance"])
	}
	if len(sleeps) != 2 || sleeps[0] != 2*time.Second || sleeps[1] != 2*time.Second {
		t.Fatalf("unexpected sleep durations: %v", sleeps)
	}

	// Exhaustion returns RateLimitError with RetryAfter populated
	srvExhaust := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "7")
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "Too fast"})
	}))
	defer srvExhaust.Close()

	var exhaustSleeps []time.Duration
	clientExhaust := remesita.NewClient(
		remesita.WithBaseURL(srvExhaust.URL),
		remesita.WithAccessToken("tok"),
		remesita.WithMaxRetries(2),
		remesita.WithSleeper(func(_ context.Context, d time.Duration) error {
			exhaustSleeps = append(exhaustSleeps, d)
			return nil
		}),
	)
	_, err = clientExhaust.Account.GetBalance(context.Background())
	var rlErr *remesita.RateLimitError
	if !errors.As(err, &rlErr) {
		t.Fatalf("expected *RateLimitError, got %T (%v)", err, err)
	}
	if rlErr.RetryAfter != 7*time.Second {
		t.Fatalf("expected RetryAfter 7s, got %v", rlErr.RetryAfter)
	}
	if len(exhaustSleeps) != 2 {
		t.Fatalf("expected 2 retry sleeps, got %d", len(exhaustSleeps))
	}
}

func TestTypedErrorsAndSoft200(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		payload    map[string]any
		assertType func(t *testing.T, err error)
	}{
		{
			name:    "400 ValidationError",
			status:  http.StatusBadRequest,
			payload: map[string]any{"error": "Bad amount"},
			assertType: func(t *testing.T, err error) {
				var target *remesita.ValidationError
				if !errors.As(err, &target) {
					t.Fatalf("expected ValidationError, got %T", err)
				}
			},
		},
		{
			name:    "422 ValidationError",
			status:  http.StatusUnprocessableEntity,
			payload: map[string]any{"error": "Unprocessable"},
			assertType: func(t *testing.T, err error) {
				var target *remesita.ValidationError
				if !errors.As(err, &target) {
					t.Fatalf("expected ValidationError, got %T", err)
				}
			},
		},
		{
			name:    "401 AuthenticationError",
			status:  http.StatusUnauthorized,
			payload: map[string]any{"error": "Unauthorized"},
			assertType: func(t *testing.T, err error) {
				var target *remesita.AuthenticationError
				if !errors.As(err, &target) {
					t.Fatalf("expected AuthenticationError, got %T", err)
				}
			},
		},
		{
			name:    "403 PermissionError",
			status:  http.StatusForbidden,
			payload: map[string]any{"error": "Forbidden"},
			assertType: func(t *testing.T, err error) {
				var target *remesita.PermissionError
				if !errors.As(err, &target) {
					t.Fatalf("expected PermissionError, got %T", err)
				}
			},
		},
		{
			name:    "403 KycRequiredError",
			status:  http.StatusForbidden,
			payload: map[string]any{"error": "KYC needed", "code": "KYC_REQUIRED"},
			assertType: func(t *testing.T, err error) {
				var kyc *remesita.KycRequiredError
				var perm *remesita.PermissionError
				if !errors.As(err, &kyc) {
					t.Fatalf("expected KycRequiredError, got %T", err)
				}
				if !errors.As(err, &perm) {
					t.Fatalf("expected KycRequiredError to unwrap to PermissionError")
				}
			},
		},
		{
			name:    "404 NotFoundError",
			status:  http.StatusNotFound,
			payload: map[string]any{"error": "Not found"},
			assertType: func(t *testing.T, err error) {
				var target *remesita.NotFoundError
				if !errors.As(err, &target) {
					t.Fatalf("expected NotFoundError, got %T", err)
				}
			},
		},
		{
			name:    "511 TotpRequiredError",
			status:  http.StatusNetworkAuthenticationRequired,
			payload: map[string]any{"error": "TOTP step-up required"},
			assertType: func(t *testing.T, err error) {
				var target *remesita.TotpRequiredError
				if !errors.As(err, &target) {
					t.Fatalf("expected TotpRequiredError, got %T", err)
				}
			},
		},
		{
			name:    "Soft-200 RemesitaError",
			status:  http.StatusOK,
			payload: map[string]any{"success": false, "error": "Insufficient SKU quota"},
			assertType: func(t *testing.T, err error) {
				var target *remesita.RemesitaError
				if !errors.As(err, &target) {
					t.Fatalf("expected RemesitaError, got %T", err)
				}
				if target.StatusCode != http.StatusOK || target.Message != "Insufficient SKU quota" {
					t.Fatalf("unexpected soft-200 fields: %+v", target)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				writeJSON(w, tc.status, tc.payload)
			}))
			defer srv.Close()

			client := remesita.NewClient(
				remesita.WithBaseURL(srv.URL),
				remesita.WithAccessToken("tok"),
				remesita.WithMaxRetries(0),
			)
			_, err := client.Orders.CalculateBudget(context.Background(), remesita.CalculateBudgetRequest{
				SKU:             "SKU_1",
				RecipientAmount: 10.0,
			})
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			var baseErr *remesita.RemesitaError
			if !errors.As(err, &baseErr) {
				t.Fatalf("expected error to unwrap to *RemesitaError, got %T", err)
			}
			tc.assertType(t, err)
		})
	}
}

func TestPaymentAuthInitiateFeeAssumedByNormalization(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":        "processing",
			"order":         "ORD-99",
			"feeAassumedBy": "collector",
		})
	}))
	defer srv.Close()

	client := remesita.NewClient(
		remesita.WithBaseURL(srv.URL),
		remesita.WithAccessToken("tok"),
	)
	amt := 20.0
	resp, err := client.PaymentAuth.Initiate(context.Background(), remesita.InitiatePaymentRequest{
		BusinessUnitID: "bu_1",
		Amount:         &amt,
		Concept:        "Test",
		Account:        "WALLET_1",
	})
	if err != nil {
		t.Fatalf("Initiate failed: %v", err)
	}
	if resp.FeeAssumedBy != "collector" {
		t.Fatalf("expected normalized FeeAssumedBy=collector, got %q", resp.FeeAssumedBy)
	}
}

func TestCalculateMerchantAmount(t *testing.T) {
	gross, err := remesita.CalculateMerchantAmount(100.0, 3.5, 0.30)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gross != 103.94 {
		t.Fatalf("expected 103.94, got %v", gross)
	}

	client := remesita.NewClient()
	gross2, err := client.CalculateMerchantAmount(50.0, 0.0, 0.0)
	if err != nil || gross2 != 50.0 {
		t.Fatalf("expected 50.0, got %v (err=%v)", gross2, err)
	}

	if _, err := remesita.CalculateMerchantAmount(-1.0, 3.5, 0); err == nil {
		t.Fatal("expected ValidationError for negative netAmount")
	}
	if _, err := remesita.CalculateMerchantAmount(10.0, 100.0, 0); err == nil {
		t.Fatal("expected ValidationError for 100% fee")
	}
}

func TestWebhookHMACContractVectors(t *testing.T) {
	vectors := loadContractVectors(t)
	vec := vectors.WebhookHMAC
	payload := []byte(vec.Payload)
	tsTime := time.Unix(vec.Timestamp, 0)

	rawSig, err := remesita.SignPayload(payload, vec.Secret, 0)
	if err != nil {
		t.Fatalf("SignPayload raw failed: %v", err)
	}
	if rawSig != vec.RawHex {
		t.Fatalf("expected rawHex %q, got %q", vec.RawHex, rawSig)
	}

	stampedSig, err := remesita.SignPayload(payload, vec.Secret, vec.Timestamp)
	if err != nil {
		t.Fatalf("SignPayload stamped failed: %v", err)
	}
	if stampedSig != vec.ExpectedHeader {
		t.Fatalf("expected stamped header %q, got %q", vec.ExpectedHeader, stampedSig)
	}

	// Verify raw hex (lowercase and uppercase)
	if !remesita.VerifySignature(payload, vec.RawHex, vec.Secret) {
		t.Fatal("expected rawHex verification to succeed")
	}
	if !remesita.VerifySignature(payload, strings.ToUpper(vec.RawHex), vec.Secret) {
		t.Fatal("expected uppercase rawHex verification to succeed")
	}

	// Verify stamped within tolerance
	if !remesita.VerifySignature(
		payload,
		vec.ExpectedHeader,
		vec.Secret,
		remesita.WithWebhookTolerance(300*time.Second),
		remesita.WithWebhookNow(tsTime.Add(120*time.Second)),
	) {
		t.Fatal("expected stamped verification within tolerance to succeed")
	}

	// Replay tolerance exceeded
	if remesita.VerifySignature(
		payload,
		vec.ExpectedHeader,
		vec.Secret,
		remesita.WithWebhookTolerance(300*time.Second),
		remesita.WithWebhookNow(tsTime.Add(301*time.Second)),
	) {
		t.Fatal("expected expired stamped signature to fail verification")
	}

	// Tampered payload / wrong secret
	if remesita.VerifySignature([]byte(vec.Payload+" "), vec.ExpectedHeader, vec.Secret, remesita.WithWebhookNow(tsTime)) {
		t.Fatal("expected tampered payload to fail")
	}
	if remesita.VerifySignature(payload, vec.ExpectedHeader, "wrong_secret", remesita.WithWebhookNow(tsTime)) {
		t.Fatal("expected wrong secret to fail")
	}

	// WebhookVerifier ConstructEventAt
	verifier, err := remesita.NewWebhookVerifier(vec.Secret)
	if err != nil {
		t.Fatalf("NewWebhookVerifier failed: %v", err)
	}
	event, err := verifier.ConstructEventAt(payload, vec.ExpectedHeader, tsTime)
	if err != nil {
		t.Fatalf("ConstructEventAt failed: %v", err)
	}
	if event["reference"] != "RM123456" {
		t.Fatalf("expected reference RM123456, got %v", event["reference"])
	}
	if _, err := verifier.ConstructEventAt(payload, "invalid", tsTime); err == nil {
		t.Fatal("expected WebhookSignatureError on invalid header")
	} else {
		var sigErr *remesita.WebhookSignatureError
		if !errors.As(err, &sigErr) {
			t.Fatalf("expected *WebhookSignatureError, got %T", err)
		}
	}
}
