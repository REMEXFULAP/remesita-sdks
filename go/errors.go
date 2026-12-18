package remesita

import (
	"fmt"
	"strconv"
	"time"
)

// RemesitaError is the base error returned by the Remesita SDK.
type RemesitaError struct {
	Message    string
	StatusCode int
	Code       string
	ErrorCode  int
	RawBody    string
	Payload    map[string]any
}

func (e *RemesitaError) Error() string {
	if e == nil {
		return ""
	}
	msg := e.Message
	if msg == "" {
		msg = "remesita API error"
	}
	if e.StatusCode > 0 && e.Code != "" {
		return fmt.Sprintf("%s (status=%d, code=%s)", msg, e.StatusCode, e.Code)
	}
	if e.StatusCode > 0 {
		return fmt.Sprintf("%s (status=%d)", msg, e.StatusCode)
	}
	if e.Code != "" {
		return fmt.Sprintf("%s (code=%s)", msg, e.Code)
	}
	return msg
}

// ValidationError represents HTTP 400 or 422 validation errors, or invalid local arguments.
type ValidationError struct {
	*RemesitaError
}

func (e *ValidationError) Unwrap() error { return e.RemesitaError }

// AuthenticationError represents HTTP 401 unauthorized or credential errors.
type AuthenticationError struct {
	*RemesitaError
}

func (e *AuthenticationError) Unwrap() error { return e.RemesitaError }

// PermissionError represents HTTP 403 forbidden errors.
type PermissionError struct {
	*RemesitaError
}

func (e *PermissionError) Unwrap() error { return e.RemesitaError }

// KycRequiredError represents HTTP 403 responses with code == "KYC_REQUIRED".
type KycRequiredError struct {
	*PermissionError
}

func (e *KycRequiredError) Unwrap() error { return e.PermissionError }

// NotFoundError represents HTTP 404 resource not found errors.
type NotFoundError struct {
	*RemesitaError
}

func (e *NotFoundError) Unwrap() error { return e.RemesitaError }

// ConflictError represents HTTP 409 conflict errors.
type ConflictError struct {
	*RemesitaError
}

func (e *ConflictError) Unwrap() error { return e.RemesitaError }

// RateLimitError represents HTTP 429 rate limit errors after retries are exhausted.
type RateLimitError struct {
	*RemesitaError
	RetryAfter time.Duration
}

func (e *RateLimitError) Unwrap() error { return e.RemesitaError }

// TotpRequiredError represents HTTP 511 TOTP step-up required errors.
type TotpRequiredError struct {
	*RemesitaError
}

func (e *TotpRequiredError) Unwrap() error { return e.RemesitaError }

// WebhookSignatureError represents webhook HMAC verification failures.
type WebhookSignatureError struct {
	*RemesitaError
}

func (e *WebhookSignatureError) Unwrap() error { return e.RemesitaError }

func extractErrorFields(payload map[string]any, fallback string) (string, string, int) {
	if payload == nil {
		return fallback, "", 0
	}
	msg := fallback
	if rawErr, ok := payload["error"].(string); ok && rawErr != "" {
		msg = rawErr
	} else if rawMsg, ok := payload["message"].(string); ok && rawMsg != "" {
		msg = rawMsg
	}

	var code string
	if rawCode, ok := payload["code"].(string); ok {
		code = rawCode
	}

	var errorCode int
	switch v := payload["errorCode"].(type) {
	case float64:
		errorCode = int(v)
	case int:
		errorCode = v
	case string:
		if parsed, err := strconv.Atoi(v); err == nil {
			errorCode = parsed
		}
	}

	return msg, code, errorCode
}

func newAPIError(statusCode int, payload map[string]any, rawBody string, retryAfter time.Duration) error {
	fallback := fmt.Sprintf("Remesita API error (HTTP %d)", statusCode)
	if payload == nil && rawBody != "" {
		fallback = rawBody
	}
	msg, code, errorCode := extractErrorFields(payload, fallback)

	base := &RemesitaError{
		Message:    msg,
		StatusCode: statusCode,
		Code:       code,
		ErrorCode:  errorCode,
		RawBody:    rawBody,
		Payload:    payload,
	}

	effectiveStatus := statusCode
	if statusCode == 200 && errorCode > 0 {
		effectiveStatus = errorCode
	}

	if code == "KYC_REQUIRED" {
		return &KycRequiredError{PermissionError: &PermissionError{RemesitaError: base}}
	}

	switch effectiveStatus {
	case 400, 422:
		return &ValidationError{RemesitaError: base}
	case 401:
		return &AuthenticationError{RemesitaError: base}
	case 403:
		return &PermissionError{RemesitaError: base}
	case 404:
		return &NotFoundError{RemesitaError: base}
	case 409:
		return &ConflictError{RemesitaError: base}
	case 429:
		return &RateLimitError{RemesitaError: base, RetryAfter: retryAfter}
	case 511:
		return &TotpRequiredError{RemesitaError: base}
	default:
		return base
	}
}
