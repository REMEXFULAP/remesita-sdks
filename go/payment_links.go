package remesita

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// PaymentLinksService provides hosted checkout payment link endpoints.
type PaymentLinksService struct {
	transport *httpTransport
}

// Create creates a hosted checkout payment link via POST /rest/v1/payment-link.
func (s *PaymentLinksService) Create(ctx context.Context, req CreatePaymentLinkRequest) (*PaymentLinkResponse, error) {
	var out PaymentLinkResponse
	err := s.transport.doJSON(ctx, http.MethodPost, "/rest/v1/payment-link", nil, req, nil, true, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List lists payment links owned by a business unit or wallet via GET /rest/v1/payment/{businessUnitIdOrWallet}/links.
func (s *PaymentLinksService) List(ctx context.Context, businessUnitIDOrWallet string, opts *ListPaymentLinksOptions) ([]map[string]any, error) {
	var query url.Values
	if opts != nil && (opts.Page > 0 || opts.PageSize > 0) {
		query = url.Values{}
		if opts.Page > 0 {
			query.Set("pg", strconv.Itoa(opts.Page))
		}
		if opts.PageSize > 0 {
			query.Set("pgSize", strconv.Itoa(opts.PageSize))
		}
	}
	var out []map[string]any
	path := "/rest/v1/payment/" + url.PathEscape(businessUnitIDOrWallet) + "/links"
	err := s.transport.doJSON(ctx, http.MethodGet, path, query, nil, nil, true, &out)
	return out, err
}

// Delete deletes an owned payment link via DELETE /rest/v1/payment/{businessUnitId}/link/{id}.
func (s *PaymentLinksService) Delete(ctx context.Context, businessUnitID, linkID string) (map[string]any, error) {
	var out map[string]any
	path := "/rest/v1/payment/" + url.PathEscape(businessUnitID) + "/link/" + url.PathEscape(linkID)
	err := s.transport.doJSON(ctx, http.MethodDelete, path, nil, nil, nil, true, &out)
	return out, err
}
