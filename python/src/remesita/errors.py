from __future__ import annotations

from typing import Any, Dict, Optional, Tuple


class RemesitaError(Exception):
    """Base exception for all Remesita SDK errors."""

    def __init__(
        self,
        message: str,
        *,
        status_code: Optional[int] = None,
        code: Optional[str] = None,
        error_code: Optional[int] = None,
        payload: Optional[Dict[str, Any]] = None,
    ) -> None:
        super().__init__(message)
        self.message = message
        self.status_code = status_code
        self.code = code
        self.error_code = error_code
        self.payload = payload

    def __str__(self) -> str:
        parts = [self.message]
        if self.status_code is not None:
            parts.append(f"(status={self.status_code})")
        if self.code:
            parts.append(f"[code={self.code}]")
        return " ".join(parts)


class ValidationError(RemesitaError):
    """Raised on HTTP 400 / 422 validation errors or invalid local inputs."""


class AuthenticationError(RemesitaError):
    """Raised on HTTP 401 unauthorized or invalid API credentials."""


class PermissionError(RemesitaError):
    """Raised on HTTP 403 forbidden responses."""


class KycRequiredError(PermissionError):
    """Raised on HTTP 403 when code == 'KYC_REQUIRED'."""


class NotFoundError(RemesitaError):
    """Raised on HTTP 404 resource not found responses."""


class ConflictError(RemesitaError):
    """Raised on HTTP 409 conflict responses."""


class RateLimitError(RemesitaError):
    """Raised on HTTP 429 rate limit responses after retries are exhausted."""

    def __init__(
        self,
        message: str,
        *,
        status_code: Optional[int] = 429,
        code: Optional[str] = None,
        error_code: Optional[int] = None,
        payload: Optional[Dict[str, Any]] = None,
        retry_after: Optional[float] = None,
    ) -> None:
        super().__init__(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
        )
        self.retry_after = retry_after


class TotpRequiredError(RemesitaError):
    """Raised on HTTP 511 when TOTP step-up verification is required."""


class NetworkError(RemesitaError):
    """Raised when a network transport or timeout error occurs."""


class WebhookSignatureError(RemesitaError):
    """Raised when webhook signature verification fails."""


def _extract_error_fields(
    payload: Optional[Dict[str, Any]], fallback_message: str
) -> Tuple[str, Optional[str], Optional[int]]:
    if not isinstance(payload, dict):
        return fallback_message, None, None
    raw_msg = payload.get("error") or payload.get("message") or fallback_message
    message = str(raw_msg) if raw_msg else fallback_message
    raw_code = payload.get("code")
    code = str(raw_code) if raw_code is not None else None
    raw_error_code = payload.get("errorCode")
    error_code: Optional[int] = None
    if isinstance(raw_error_code, int) and not isinstance(raw_error_code, bool):
        error_code = raw_error_code
    elif isinstance(raw_error_code, str) and raw_error_code.isdigit():
        error_code = int(raw_error_code)
    return message, code, error_code


def error_from_response(
    status_code: int,
    payload: Optional[Dict[str, Any]] = None,
    *,
    fallback_message: Optional[str] = None,
    retry_after: Optional[float] = None,
) -> RemesitaError:
    """Create a typed RemesitaError from an HTTP or soft-200 error response."""
    default_msg = fallback_message or f"Remesita API error (HTTP {status_code})"
    message, code, error_code = _extract_error_fields(payload, default_msg)

    effective_code = error_code if status_code == 200 and error_code is not None else status_code

    if code == "KYC_REQUIRED":
        return KycRequiredError(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
        )
    if effective_code in (400, 422):
        return ValidationError(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
        )
    if effective_code == 401:
        return AuthenticationError(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
        )
    if effective_code == 403:
        return PermissionError(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
        )
    if effective_code == 404:
        return NotFoundError(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
        )
    if effective_code == 409:
        return ConflictError(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
        )
    if effective_code == 429:
        return RateLimitError(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
            retry_after=retry_after,
        )
    if effective_code == 511:
        return TotpRequiredError(
            message,
            status_code=status_code,
            code=code,
            error_code=error_code,
            payload=payload,
        )
    return RemesitaError(
        message,
        status_code=status_code,
        code=code,
        error_code=error_code,
        payload=payload,
    )
