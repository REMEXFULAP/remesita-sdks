package remesita

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultBaseURL is the production Remesita API origin.
	DefaultBaseURL = "https://api.remesita.com"
	// DefaultTimeout is the default HTTP request timeout.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxRetries is the default number of retries on HTTP 429 responses.
	DefaultMaxRetries = 3
	defaultUserAgent  = "remesita-sdk-go/1.0.0"
)

// HTTPDoer abstracts http.Client.Do for testing and custom transports.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Sleeper pauses between retry attempts while respecting context cancellation.
type Sleeper func(ctx context.Context, d time.Duration) error

// DefaultSleeper waits for duration d or returns ctx.Err() if cancelled.
func DefaultSleeper(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// NormalizeBearerToken strips any leading case-insensitive "Bearer " prefix and whitespace.
func NormalizeBearerToken(token string) string {
	cleaned := strings.TrimSpace(token)
	for len(cleaned) >= 7 && strings.EqualFold(cleaned[:7], "bearer ") {
		cleaned = strings.TrimSpace(cleaned[7:])
	}
	if strings.EqualFold(cleaned, "bearer") {
		return ""
	}
	return cleaned
}

// ParseRetryAfter parses a Retry-After header (seconds or HTTP-date).
func ParseRetryAfter(h http.Header) (time.Duration, bool) {
	if h == nil {
		return 0, false
	}
	raw := strings.TrimSpace(h.Get("Retry-After"))
	if raw == "" {
		return 0, false
	}
	if secs, err := strconv.ParseFloat(raw, 64); err == nil && !math.IsNaN(secs) && !math.IsInf(secs, 0) {
		if secs <= 0 {
			return 0, true
		}
		return time.Duration(secs * float64(time.Second)), true
	}
	if t, err := http.ParseTime(raw); err == nil {
		d := time.Until(t)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

type httpTransport struct {
	baseURL    string
	apiKey     string
	apiSecret  string
	maxRetries int
	userAgent  string
	doer       HTTPDoer
	sleeper    Sleeper

	mu          sync.RWMutex
	accessToken string
	authMu      sync.Mutex
}

func (t *httpTransport) getAccessToken() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.accessToken
}

func (t *httpTransport) setAccessToken(token string) string {
	normalized := NormalizeBearerToken(token)
	t.mu.Lock()
	t.accessToken = normalized
	t.mu.Unlock()
	return normalized
}

func (t *httpTransport) hasCredentials() bool {
	return t.apiKey != "" && t.apiSecret != ""
}

func (t *httpTransport) authenticate(ctx context.Context, apiKey, apiSecret string) (*AuthResponse, error) {
	t.authMu.Lock()
	defer t.authMu.Unlock()
	return t.authenticateLocked(ctx, apiKey, apiSecret)
}

func (t *httpTransport) authenticateLocked(ctx context.Context, apiKey, apiSecret string) (*AuthResponse, error) {
	if apiKey == "" {
		apiKey = t.apiKey
	}
	if apiSecret == "" {
		apiSecret = t.apiSecret
	}
	if apiKey == "" || apiSecret == "" {
		return nil, &AuthenticationError{
			RemesitaError: &RemesitaError{
				Message:    "api_key and api_secret are required to authenticate",
				StatusCode: http.StatusUnauthorized,
			},
		}
	}

	reqBody := map[string]string{
		"api_key":    apiKey,
		"api_secret": apiSecret,
	}
	var resp AuthResponse
	if err := t.doJSON(ctx, http.MethodPost, "/rest/v1/auth", nil, reqBody, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.AccessToken != "" {
		normalized := t.setAccessToken(resp.AccessToken)
		resp.AccessToken = normalized
	}
	return &resp, nil
}

func (t *httpTransport) ensureToken(ctx context.Context) (string, error) {
	if tok := t.getAccessToken(); tok != "" {
		return tok, nil
	}
	if !t.hasCredentials() {
		return "", &AuthenticationError{
			RemesitaError: &RemesitaError{
				Message:    "authentication required: provide access token or API key and secret",
				StatusCode: http.StatusUnauthorized,
			},
		}
	}
	t.authMu.Lock()
	defer t.authMu.Unlock()
	if tok := t.getAccessToken(); tok != "" {
		return tok, nil
	}
	if _, err := t.authenticateLocked(ctx, t.apiKey, t.apiSecret); err != nil {
		return "", err
	}
	return t.getAccessToken(), nil
}

func (t *httpTransport) buildURL(path string, query url.Values) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	full := t.baseURL + path
	if len(query) > 0 {
		full += "?" + query.Encode()
	}
	return full
}

func (t *httpTransport) doJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body any,
	extraHeaders map[string]string,
	requiresAuth bool,
	out any,
) error {
	if ctx == nil {
		ctx = context.Background()
	}
	var bodyBytes []byte
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return &ValidationError{
				RemesitaError: &RemesitaError{
					Message: "failed to encode request JSON: " + err.Error(),
				},
			}
		}
		bodyBytes = encoded
	}

	targetURL := t.buildURL(path, query)
	authRetried := false
	rateLimitAttempt := 0

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		var tokenUsed string
		if requiresAuth {
			var err error
			tokenUsed, err = t.ensureToken(ctx)
			if err != nil {
				return err
			}
		}

		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), targetURL, bodyReader)
		if err != nil {
			return &RemesitaError{Message: "failed to build HTTP request: " + err.Error()}
		}

		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", t.userAgent)
		if bodyBytes != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range extraHeaders {
			if v != "" && !strings.EqualFold(k, "authorization") {
				req.Header.Set(k, v)
			}
		}
		if requiresAuth && tokenUsed != "" {
			req.Header.Set("Authorization", "Bearer "+tokenUsed)
		}

		resp, err := t.doer.Do(req)
		if err != nil {
			return &RemesitaError{Message: "network request failed: " + err.Error()}
		}

		rawBytes, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return &RemesitaError{
				Message:    "failed to read response body: " + readErr.Error(),
				StatusCode: resp.StatusCode,
			}
		}

		rawText := strings.TrimSpace(string(rawBytes))
		var payloadMap map[string]any
		if rawText != "" {
			_ = json.Unmarshal(rawBytes, &payloadMap)
		}

		if resp.StatusCode == http.StatusUnauthorized && requiresAuth && !authRetried && t.hasCredentials() {
			authRetried = true
			t.authMu.Lock()
			if t.getAccessToken() == tokenUsed || t.getAccessToken() == "" {
				_, authErr := t.authenticateLocked(ctx, t.apiKey, t.apiSecret)
				t.authMu.Unlock()
				if authErr != nil {
					return authErr
				}
			} else {
				t.authMu.Unlock()
			}
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			retryAfter, hasRetryAfter := ParseRetryAfter(resp.Header)
			if rateLimitAttempt < t.maxRetries {
				delay := retryAfter
				if !hasRetryAfter {
					delay = time.Duration(float64(500*time.Millisecond) * math.Pow(2, float64(rateLimitAttempt)))
				}
				rateLimitAttempt++
				if sleepErr := t.sleeper(ctx, delay); sleepErr != nil {
					return sleepErr
				}
				continue
			}
			return newAPIError(resp.StatusCode, payloadMap, rawText, retryAfter)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if payloadMap != nil {
				if success, ok := payloadMap["success"].(bool); ok && !success {
					return newAPIError(resp.StatusCode, payloadMap, rawText, 0)
				}
			}
			if out != nil && rawText != "" {
				if err := json.Unmarshal(rawBytes, out); err != nil {
					return &RemesitaError{
						Message:    "failed to decode response JSON: " + err.Error(),
						StatusCode: resp.StatusCode,
						RawBody:    rawText,
					}
				}
			}
			return nil
		}

		return newAPIError(resp.StatusCode, payloadMap, rawText, 0)
	}
}
