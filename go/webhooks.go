package remesita

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DefaultWebhookTolerance is the default replay protection window (5 minutes).
const DefaultWebhookTolerance = 300 * time.Second

type webhookConfig struct {
	tolerance time.Duration
	now       func() time.Time
}

// WebhookOption customizes webhook verification behavior.
type WebhookOption func(*webhookConfig)

// WithWebhookTolerance configures the maximum allowed age for timestamped webhook signatures.
// A non-positive duration disables timestamp age validation.
func WithWebhookTolerance(d time.Duration) WebhookOption {
	return func(c *webhookConfig) {
		c.tolerance = d
	}
}

// WithWebhookNow overrides the current clock time for deterministic testing.
func WithWebhookNow(now time.Time) WebhookOption {
	return func(c *webhookConfig) {
		c.now = func() time.Time { return now }
	}
}

func computeHMAC(message []byte, secret string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(message)
	return mac.Sum(nil)
}

// SignPayload computes a Remesita HMAC-SHA256 signature for a webhook payload.
// When timestamp > 0, returns "t=<ts>,v1=<hex>" signed over "<ts>.<rawBody>".
// When timestamp <= 0, returns raw lowercase "<hex>" signed over "<rawBody>".
func SignPayload(payload []byte, secret string, timestamp int64) (string, error) {
	if secret == "" {
		return "", &ValidationError{
			RemesitaError: &RemesitaError{Message: "webhook secret must not be empty"},
		}
	}
	if timestamp > 0 {
		msg := append([]byte(strconv.FormatInt(timestamp, 10)+"."), payload...)
		digest := hex.EncodeToString(computeHMAC(msg, secret))
		return fmt.Sprintf("t=%d,v1=%s", timestamp, digest), nil
	}
	return hex.EncodeToString(computeHMAC(payload, secret)), nil
}

func parseStampedSignature(header string) (int64, []string, bool) {
	parts := strings.Split(header, ",")
	var tsStr string
	var sigs []string
	hasTS := false
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			return 0, nil, false
		}
		k := strings.TrimSpace(kv[0])
		v := strings.TrimSpace(kv[1])
		switch k {
		case "t":
			tsStr = v
			hasTS = true
		case "v1":
			sigs = append(sigs, v)
		}
	}
	if !hasTS || len(sigs) == 0 {
		return 0, nil, false
	}
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil || ts < 0 {
		return 0, nil, false
	}
	return ts, sigs, true
}

// VerifySignature verifies a Remesita webhook HMAC-SHA256 signature in constant time.
// Supports both "t=<ts>,v1=<hex>" (over "<ts>.<rawBody>") and raw "<hex>" (over "<rawBody>").
func VerifySignature(payload []byte, signatureHeader string, secret string, opts ...WebhookOption) bool {
	if secret == "" {
		return false
	}
	header := strings.TrimSpace(signatureHeader)
	if header == "" {
		return false
	}

	cfg := webhookConfig{
		tolerance: DefaultWebhookTolerance,
		now:       time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if strings.Contains(header, "t=") || strings.Contains(header, "v1=") {
		ts, candidates, ok := parseStampedSignature(header)
		if !ok {
			return false
		}
		if cfg.tolerance > 0 {
			nowSec := cfg.now().Unix()
			diff := nowSec - ts
			if diff < 0 {
				diff = -diff
			}
			if time.Duration(diff)*time.Second > cfg.tolerance {
				return false
			}
		}
		msg := append([]byte(strconv.FormatInt(ts, 10)+"."), payload...)
		expected := computeHMAC(msg, secret)
		for _, candidate := range candidates {
			decoded, err := hex.DecodeString(candidate)
			if err == nil && len(decoded) == sha256.Size && hmac.Equal(expected, decoded) {
				return true
			}
		}
		return false
	}

	decoded, err := hex.DecodeString(header)
	if err != nil || len(decoded) != sha256.Size {
		return false
	}
	expectedRaw := computeHMAC(payload, secret)
	return hmac.Equal(expectedRaw, decoded)
}

// WebhookVerifier provides stateful signing and verification for Remesita webhooks.
type WebhookVerifier struct {
	secret    string
	tolerance time.Duration
}

// NewWebhookVerifier constructs a WebhookVerifier with the given secret and options.
func NewWebhookVerifier(secret string, opts ...WebhookOption) (*WebhookVerifier, error) {
	if secret == "" {
		return nil, &ValidationError{
			RemesitaError: &RemesitaError{Message: "webhook secret must not be empty"},
		}
	}
	cfg := webhookConfig{
		tolerance: DefaultWebhookTolerance,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &WebhookVerifier{
		secret:    secret,
		tolerance: cfg.tolerance,
	}, nil
}

// Sign computes a webhook signature using the verifier's secret.
func (v *WebhookVerifier) Sign(payload []byte, timestamp int64) (string, error) {
	return SignPayload(payload, v.secret, timestamp)
}

// Verify checks the signature against the current wall-clock time.
func (v *WebhookVerifier) Verify(payload []byte, signatureHeader string) bool {
	return VerifySignature(payload, signatureHeader, v.secret, WithWebhookTolerance(v.tolerance))
}

// VerifyAt checks the signature against a specific reference timestamp.
func (v *WebhookVerifier) VerifyAt(payload []byte, signatureHeader string, now time.Time) bool {
	return VerifySignature(
		payload,
		signatureHeader,
		v.secret,
		WithWebhookTolerance(v.tolerance),
		WithWebhookNow(now),
	)
}

// ConstructEvent verifies the signature and parses the JSON payload into a map.
func (v *WebhookVerifier) ConstructEvent(payload []byte, signatureHeader string) (map[string]any, error) {
	return v.ConstructEventAt(payload, signatureHeader, time.Now())
}

// ConstructEventAt verifies the signature at a specific reference time and parses the JSON payload.
func (v *WebhookVerifier) ConstructEventAt(payload []byte, signatureHeader string, now time.Time) (map[string]any, error) {
	if !v.VerifyAt(payload, signatureHeader, now) {
		return nil, &WebhookSignatureError{
			RemesitaError: &RemesitaError{Message: "invalid webhook signature"},
		}
	}
	var event map[string]any
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, &ValidationError{
			RemesitaError: &RemesitaError{Message: "invalid webhook JSON payload: " + err.Error()},
		}
	}
	if event == nil {
		return nil, &ValidationError{
			RemesitaError: &RemesitaError{Message: "webhook JSON payload must be an object"},
		}
	}
	return event, nil
}
