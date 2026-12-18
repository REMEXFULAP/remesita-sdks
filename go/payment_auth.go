package remesita

import (
	"context"
	"net/http"
)

// PaymentAuthService provides business payment authorization flow endpoints.
type PaymentAuthService struct {
	transport *httpTransport
}

// Initiate initiates a direct payment capture or quotation via POST /rest/v1/payment/initiate.
// Normalizes FeeAssumedBy from FeeAssumedBy ?? FeeAassumedBy.
func (s *PaymentAuthService) Initiate(ctx context.Context, req InitiatePaymentRequest) (*InitiatePaymentResponse, error) {
	if req.FeeAssumedBy == "" && req.FeeAassumedBy != "" {
		req.FeeAssumedBy = req.FeeAassumedBy
	}
	var out InitiatePaymentResponse
	err := s.transport.doJSON(ctx, http.MethodPost, "/rest/v1/payment/initiate", nil, req, nil, true, &out)
	if err != nil {
		return nil, err
	}
	if out.FeeAssumedBy == "" && out.FeeAassumedBy != "" {
		out.FeeAssumedBy = out.FeeAassumedBy
	}
	return &out, nil
}

// InitAuthorization starts a reusable payer payment authorization flow via POST /rest/v1/payment/authorization/init.
func (s *PaymentAuthService) InitAuthorization(ctx context.Context, req InitAuthorizationRequest) (*AuthorizationInitResponse, error) {
	var out AuthorizationInitResponse
	err := s.transport.doJSON(ctx, http.MethodPost, "/rest/v1/payment/authorization/init", nil, req, nil, true, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// RequestAuthorizationCode dispatches a 2FA code to the selected channel via POST /rest/v1/payment/authorization/request.
func (s *PaymentAuthService) RequestAuthorizationCode(ctx context.Context, req RequestAuthorizationCodeRequest) (*AuthorizationRequestResponse, error) {
	var out AuthorizationRequestResponse
	err := s.transport.doJSON(ctx, http.MethodPost, "/rest/v1/payment/authorization/request", nil, req, nil, true, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ValidateAuthorization validates the payer 2FA code via POST /rest/v1/payment/authorization/validate.
func (s *PaymentAuthService) ValidateAuthorization(ctx context.Context, req ValidateAuthorizationRequest) (map[string]any, error) {
	var out map[string]any
	err := s.transport.doJSON(ctx, http.MethodPost, "/rest/v1/payment/authorization/validate", nil, req, nil, true, &out)
	return out, err
}
