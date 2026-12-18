package remesita

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// OrdersService provides disbursement order, budget, P2P, and delivery zone endpoints.
type OrdersService struct {
	transport *httpTransport
}

// Create creates and enqueues a disbursement or service order via PUT /rest/v1/operation/order.
func (s *OrdersService) Create(ctx context.Context, req CreateOrderRequest) (map[string]any, error) {
	var out map[string]any
	err := s.transport.doJSON(ctx, http.MethodPut, "/rest/v1/operation/order", nil, req, nil, true, &out)
	return out, err
}

// Get retrieves order status and details by reference via GET /rest/v1/operation/order/{reference}.
func (s *OrdersService) Get(ctx context.Context, reference string) (map[string]any, error) {
	var out map[string]any
	path := "/rest/v1/operation/order/" + url.PathEscape(reference)
	err := s.transport.doJSON(ctx, http.MethodGet, path, nil, nil, nil, true, &out)
	return out, err
}

// CalculateBudget computes a live quotation/budget via POST /rest/v1/operation/budget.
func (s *OrdersService) CalculateBudget(ctx context.Context, req CalculateBudgetRequest) (map[string]any, error) {
	var out map[string]any
	err := s.transport.doJSON(ctx, http.MethodPost, "/rest/v1/operation/budget", nil, req, nil, true, &out)
	return out, err
}

// ListP2P lists paginated P2P operations via GET /rest/v1/operation/p2p.
func (s *OrdersService) ListP2P(ctx context.Context, opts *ListP2POptions) (any, error) {
	var query url.Values
	if opts != nil {
		q := url.Values{}
		if opts.Page > 0 {
			q.Set("pg", strconv.Itoa(opts.Page))
		}
		if opts.PageSize > 0 {
			q.Set("pgSize", strconv.Itoa(opts.PageSize))
		}
		if opts.Start != "" {
			q.Set("start", opts.Start)
		}
		if opts.End != "" {
			q.Set("end", opts.End)
		}
		if len(q) > 0 {
			query = q
		}
	}
	var out any
	err := s.transport.doJSON(ctx, http.MethodGet, "/rest/v1/operation/p2p", query, nil, nil, true, &out)
	return out, err
}

// ListDeliveryZones lists cash delivery zones for a country ISO2 code via GET /rest/v1/operation/delivery-zone/{iso2}.
func (s *OrdersService) ListDeliveryZones(ctx context.Context, iso2 string, opts *ListDeliveryZonesOptions) ([]map[string]any, error) {
	var query url.Values
	if opts != nil {
		q := url.Values{}
		if opts.Currency != "" {
			q.Set("currency", opts.Currency)
		}
		if opts.SKU != "" {
			q.Set("sku", opts.SKU)
		}
		if len(q) > 0 {
			query = q
		}
	}
	var out []map[string]any
	path := "/rest/v1/operation/delivery-zone/" + url.PathEscape(iso2)
	err := s.transport.doJSON(ctx, http.MethodGet, path, query, nil, nil, false, &out)
	return out, err
}
