package remesita

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// WalletService provides wallet summary, transactions, export, P2P transfers, and cancellation endpoints.
type WalletService struct {
	transport *httpTransport
}

// Get retrieves wallet address, balances, remaining quota, and recent transactions via GET /rest/v1/wallet.
func (s *WalletService) Get(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := s.transport.doJSON(ctx, http.MethodGet, "/rest/v1/wallet", nil, nil, nil, true, &out)
	return out, err
}

// ListTransactions lists paginated and filtered wallet transactions via GET /rest/v1/wallet/transactions/{pg}/{pgSize}.
func (s *WalletService) ListTransactions(ctx context.Context, pg, pgSize int, opts *ListWalletTransactionsOptions) (any, error) {
	if pg <= 0 {
		pg = 1
	}
	if pgSize <= 0 {
		pgSize = 25
	}
	var query url.Values
	if opts != nil {
		q := url.Values{}
		if opts.WalletID != nil {
			q.Set("walletId", strconv.Itoa(*opts.WalletID))
		}
		if opts.BalanceType != "" {
			q.Set("balanceType", opts.BalanceType)
		}
		if opts.Currency != "" {
			q.Set("currency", opts.Currency)
		}
		if opts.Query != "" {
			q.Set("q", opts.Query)
		}
		if opts.From != "" {
			q.Set("from", opts.From)
		}
		if opts.To != "" {
			q.Set("to", opts.To)
		}
		if len(q) > 0 {
			query = q
		}
	}
	var out any
	path := fmt.Sprintf("/rest/v1/wallet/transactions/%d/%d", pg, pgSize)
	err := s.transport.doJSON(ctx, http.MethodGet, path, query, nil, nil, true, &out)
	return out, err
}

// ExportTransactions triggers a wallet transactions export via POST /rest/v1/wallet/transactions/export.
func (s *WalletService) ExportTransactions(ctx context.Context, req *ExportTransactionsRequest) (map[string]any, error) {
	var out map[string]any
	var body any
	if req != nil {
		body = req
	}
	err := s.transport.doJSON(ctx, http.MethodPost, "/rest/v1/wallet/transactions/export", nil, body, nil, true, &out)
	return out, err
}

// Transfer executes a P2P/C2C wallet transfer via POST /rest/v1/wallet/transfer/{uid}.
// Supports optional TOTP headers: x-totp-code, x-totp-seed, and x-transfer-autorization-code.
func (s *WalletService) Transfer(ctx context.Context, uid string, req WalletTransferRequest) (map[string]any, error) {
	headers := map[string]string{}
	if req.TotpCode != "" {
		headers["x-totp-code"] = req.TotpCode
	}
	if req.TotpSeed != "" {
		headers["x-totp-seed"] = req.TotpSeed
	}
	if req.TransferAuthorizationCode != "" {
		headers["x-transfer-autorization-code"] = req.TransferAuthorizationCode
	}
	if len(headers) == 0 {
		headers = nil
	}

	var out map[string]any
	path := "/rest/v1/wallet/transfer/" + url.PathEscape(uid)
	err := s.transport.doJSON(ctx, http.MethodPost, path, nil, req, headers, true, &out)
	return out, err
}

// CancelTransfer cancels an owned scheduled pending wallet transfer via DELETE /rest/v1/wallet/transfer/{tid}/cancel.
func (s *WalletService) CancelTransfer(ctx context.Context, tid string) (map[string]any, error) {
	var out map[string]any
	path := "/rest/v1/wallet/transfer/" + url.PathEscape(tid) + "/cancel"
	err := s.transport.doJSON(ctx, http.MethodDelete, path, nil, nil, nil, true, &out)
	return out, err
}
