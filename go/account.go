package remesita

import (
	"context"
	"net/http"
	"net/url"
)

// AccountService provides profile, business unit, balance, and limits endpoints.
type AccountService struct {
	transport *httpTransport
}

// GetProfile retrieves the authenticated customer profile via GET /rest/v1/me.
func (s *AccountService) GetProfile(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := s.transport.doJSON(ctx, http.MethodGet, "/rest/v1/me", nil, nil, nil, true, &out)
	return out, err
}

// UpdateProfile updates customer profile fields via PATCH /rest/v1/me.
func (s *AccountService) UpdateProfile(ctx context.Context, req UpdateProfileRequest) (map[string]any, error) {
	var out map[string]any
	err := s.transport.doJSON(ctx, http.MethodPatch, "/rest/v1/me", nil, req, nil, true, &out)
	return out, err
}

// ListBusinesses lists business units owned by the authenticated user via GET /rest/v1/business.
func (s *AccountService) ListBusinesses(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	err := s.transport.doJSON(ctx, http.MethodGet, "/rest/v1/business", nil, nil, nil, true, &out)
	return out, err
}

// LookupUserByCode retrieves public customer details by code via GET /rest/v1/user/lookup-code/{code}.
func (s *AccountService) LookupUserByCode(ctx context.Context, code string) (map[string]any, error) {
	var out map[string]any
	path := "/rest/v1/user/lookup-code/" + url.PathEscape(code)
	err := s.transport.doJSON(ctx, http.MethodGet, path, nil, nil, nil, true, &out)
	return out, err
}

// GetBalance retrieves the consolidated wallet/account balance via GET /rest/v1/balance.
func (s *AccountService) GetBalance(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := s.transport.doJSON(ctx, http.MethodGet, "/rest/v1/balance", nil, nil, nil, true, &out)
	return out, err
}

// GetLimits retrieves level limits and enabled SKUs via GET /rest/v1/limits.
func (s *AccountService) GetLimits(ctx context.Context, locale string) (map[string]any, error) {
	var query url.Values
	if locale != "" {
		query = url.Values{}
		query.Set("locale", locale)
	}
	var out map[string]any
	err := s.transport.doJSON(ctx, http.MethodGet, "/rest/v1/limits", query, nil, nil, true, &out)
	return out, err
}
