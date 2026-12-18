package remesita

import "context"

// AuthService provides authentication endpoints.
type AuthService struct {
	transport *httpTransport
}

// Authenticate exchanges the configured API key and secret for an access token via POST /rest/v1/auth.
func (s *AuthService) Authenticate(ctx context.Context) (*AuthResponse, error) {
	return s.transport.authenticate(ctx, "", "")
}

// AuthenticateWithCredentials exchanges explicit API credentials for an access token via POST /rest/v1/auth.
func (s *AuthService) AuthenticateWithCredentials(ctx context.Context, apiKey, apiSecret string) (*AuthResponse, error) {
	return s.transport.authenticate(ctx, apiKey, apiSecret)
}
