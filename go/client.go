package remesita

import (
	"math"
	"net/http"
	"strings"
	"time"
)

// Client is the official Go client for the Remesita REST API.
type Client struct {
	transport *httpTransport

	Auth         *AuthService
	Account      *AccountService
	PaymentLinks *PaymentLinksService
	PaymentAuth  *PaymentAuthService
	Orders       *OrdersService
	Wallet       *WalletService
}

// Option configures a Client instance.
type Option func(*clientConfig)

type clientConfig struct {
	baseURL     string
	apiKey      string
	apiSecret   string
	accessToken string
	timeout     time.Duration
	maxRetries  int
	userAgent   string
	doer        HTTPDoer
	sleeper     Sleeper
}

// WithBaseURL sets the Remesita API base URL (trailing slashes are stripped).
func WithBaseURL(baseURL string) Option {
	return func(c *clientConfig) {
		c.baseURL = baseURL
	}
}

// WithAPIKey sets the API key for lazy authentication and automatic 401 refresh.
func WithAPIKey(apiKey string) Option {
	return func(c *clientConfig) {
		c.apiKey = apiKey
	}
}

// WithAPISecret sets the API secret for lazy authentication and automatic 401 refresh.
func WithAPISecret(apiSecret string) Option {
	return func(c *clientConfig) {
		c.apiSecret = apiSecret
	}
}

// WithCredentials sets both API key and API secret.
func WithCredentials(apiKey, apiSecret string) Option {
	return func(c *clientConfig) {
		c.apiKey = apiKey
		c.apiSecret = apiSecret
	}
}

// WithAccessToken sets an initial bearer access token (any leading "Bearer " prefix is stripped).
func WithAccessToken(token string) Option {
	return func(c *clientConfig) {
		c.accessToken = token
	}
}

// WithTimeout configures the default HTTP client timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(c *clientConfig) {
		if timeout > 0 {
			c.timeout = timeout
		}
	}
}

// WithMaxRetries configures the maximum number of retries on HTTP 429 responses.
func WithMaxRetries(maxRetries int) Option {
	return func(c *clientConfig) {
		if maxRetries >= 0 {
			c.maxRetries = maxRetries
		}
	}
}

// WithHTTPClient injects a custom HTTPDoer (such as *http.Client or mock transport).
func WithHTTPClient(doer HTTPDoer) Option {
	return func(c *clientConfig) {
		c.doer = doer
	}
}

// WithSleeper injects a custom Sleeper for retry backoff tests.
func WithSleeper(sleeper Sleeper) Option {
	return func(c *clientConfig) {
		c.sleeper = sleeper
	}
}

// WithUserAgent overrides the outgoing User-Agent header.
func WithUserAgent(userAgent string) Option {
	return func(c *clientConfig) {
		if userAgent != "" {
			c.userAgent = userAgent
		}
	}
}

// NewClient constructs a new Remesita API client with the supplied options.
func NewClient(opts ...Option) *Client {
	cfg := clientConfig{
		baseURL:    DefaultBaseURL,
		timeout:    DefaultTimeout,
		maxRetries: DefaultMaxRetries,
		userAgent:  defaultUserAgent,
		sleeper:    DefaultSleeper,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	cleanBase := strings.TrimRight(strings.TrimSpace(cfg.baseURL), "/")
	if cleanBase == "" {
		cleanBase = DefaultBaseURL
	}
	doer := cfg.doer
	if doer == nil {
		doer = &http.Client{Timeout: cfg.timeout}
	}

	transport := &httpTransport{
		baseURL:     cleanBase,
		apiKey:      cfg.apiKey,
		apiSecret:   cfg.apiSecret,
		accessToken: NormalizeBearerToken(cfg.accessToken),
		maxRetries:  cfg.maxRetries,
		userAgent:   cfg.userAgent,
		doer:        doer,
		sleeper:     cfg.sleeper,
	}

	c := &Client{transport: transport}
	c.Auth = &AuthService{transport: transport}
	c.Account = &AccountService{transport: transport}
	c.PaymentLinks = &PaymentLinksService{transport: transport}
	c.PaymentAuth = &PaymentAuthService{transport: transport}
	c.Orders = &OrdersService{transport: transport}
	c.Wallet = &WalletService{transport: transport}
	return c
}

// BaseURL returns the normalized API base URL.
func (c *Client) BaseURL() string {
	return c.transport.baseURL
}

// AccessToken returns the current normalized raw access token (without "Bearer ").
func (c *Client) AccessToken() string {
	return c.transport.getAccessToken()
}

// SetAccessToken normalizes and updates the client's bearer access token.
func (c *Client) SetAccessToken(token string) string {
	return c.transport.setAccessToken(token)
}

// CalculateMerchantAmount calculates the gross charge amount required so the merchant nets netAmount
// after percentage and fixed fees: (netAmount + fixedFee) / (1 - feePercentage/100), rounded to 2 decimals.
func CalculateMerchantAmount(netAmount, feePercentage, fixedFee float64) (float64, error) {
	if netAmount < 0 {
		return 0, &ValidationError{
			RemesitaError: &RemesitaError{Message: "netAmount must be non-negative"},
		}
	}
	if feePercentage < 0 || feePercentage >= 100 {
		return 0, &ValidationError{
			RemesitaError: &RemesitaError{Message: "feePercentage must be >= 0 and < 100"},
		}
	}
	if fixedFee < 0 {
		return 0, &ValidationError{
			RemesitaError: &RemesitaError{Message: "fixedFee must be non-negative"},
		}
	}
	divisor := 1.0 - (feePercentage / 100.0)
	gross := (netAmount + fixedFee) / divisor
	return math.Round(gross*100) / 100, nil
}

// CalculateMerchantAmount delegates to the package-level CalculateMerchantAmount helper.
func (c *Client) CalculateMerchantAmount(netAmount, feePercentage, fixedFee float64) (float64, error) {
	return CalculateMerchantAmount(netAmount, feePercentage, fixedFee)
}
