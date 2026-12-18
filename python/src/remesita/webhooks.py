from __future__ import annotations

import hashlib
import hmac
import json
import re
import time
from typing import Any, Dict, List, Optional, Tuple, Union

from .errors import ValidationError, WebhookSignatureError

_HEX_RE = re.compile(r"^[0-9a-fA-F]{64}$")
DEFAULT_TOLERANCE_SECONDS = 300


def _to_bytes(payload: Union[str, bytes]) -> bytes:
    if isinstance(payload, bytes):
        return payload
    if isinstance(payload, str):
        return payload.encode("utf-8")
    raise TypeError("payload must be str or bytes")


def _compute_hmac_hex(message: bytes, secret: str) -> str:
    return hmac.new(secret.encode("utf-8"), message, hashlib.sha256).hexdigest()


def sign_payload(
    payload: Union[str, bytes],
    secret: str,
    timestamp: Optional[int] = None,
) -> str:
    """Sign a webhook payload with HMAC-SHA256.

    When ``timestamp`` is provided, produces ``t=<ts>,v1=<hex>`` over ``<ts>.<rawBody>``.
    When ``timestamp`` is ``None``, produces a raw hex digest over ``<rawBody>``.
    """
    if not secret:
        raise ValidationError("Webhook secret must not be empty.")
    raw_bytes = _to_bytes(payload)
    if timestamp is not None:
        ts = int(timestamp)
        signed_message = f"{ts}.".encode("utf-8") + raw_bytes
        digest = _compute_hmac_hex(signed_message, secret)
        return f"t={ts},v1={digest}"
    return _compute_hmac_hex(raw_bytes, secret)


def _parse_stamped_header(header: str) -> Optional[Tuple[int, List[str]]]:
    parts = [part.strip() for part in header.split(",") if part.strip()]
    timestamp_str: Optional[str] = None
    signatures: List[str] = []
    for part in parts:
        if "=" not in part:
            return None
        key, value = part.split("=", 1)
        key = key.strip()
        value = value.strip()
        if key == "t":
            timestamp_str = value
        elif key == "v1":
            signatures.append(value)
    if timestamp_str is None or not signatures:
        return None
    try:
        ts = int(timestamp_str)
    except ValueError:
        return None
    if ts < 0:
        return None
    return ts, signatures


def verify_signature(
    payload: Union[str, bytes],
    signature_header: Optional[str],
    secret: str,
    *,
    tolerance_seconds: Optional[int] = DEFAULT_TOLERANCE_SECONDS,
    now: Optional[int] = None,
) -> bool:
    """Verify a Remesita webhook HMAC-SHA256 signature in constant time.

    Supports both:
    - Timestamped header: ``t=<ts>,v1=<hex>`` signed over ``<ts>.<rawBody>``
    - Raw hex header: ``<hex>`` signed over ``<rawBody>``
    """
    if not signature_header or not secret:
        return False

    header = signature_header.strip()
    if not header:
        return False

    raw_bytes = _to_bytes(payload)

    if "t=" in header or "v1=" in header:
        parsed = _parse_stamped_header(header)
        if parsed is None:
            return False
        ts, candidates = parsed
        if tolerance_seconds is not None and tolerance_seconds > 0:
            current_ts = int(time.time()) if now is None else int(now)
            if abs(current_ts - ts) > tolerance_seconds:
                return False
        signed_message = f"{ts}.".encode("utf-8") + raw_bytes
        expected = _compute_hmac_hex(signed_message, secret)
        for candidate in candidates:
            if _HEX_RE.match(candidate) and hmac.compare_digest(expected, candidate.lower()):
                return True
        return False

    if not _HEX_RE.match(header):
        return False
    expected_raw = _compute_hmac_hex(raw_bytes, secret)
    return hmac.compare_digest(expected_raw, header.lower())


class WebhookVerifier:
    """Stateful helper for signing and verifying Remesita webhook payloads."""

    def __init__(
        self,
        secret: str,
        *,
        tolerance_seconds: Optional[int] = DEFAULT_TOLERANCE_SECONDS,
    ) -> None:
        if not secret:
            raise ValidationError("Webhook secret must not be empty.")
        self.secret = secret
        self.tolerance_seconds = tolerance_seconds

    def sign(
        self,
        payload: Union[str, bytes],
        timestamp: Optional[int] = None,
    ) -> str:
        return sign_payload(payload, self.secret, timestamp=timestamp)

    def verify(
        self,
        payload: Union[str, bytes],
        signature_header: Optional[str],
        *,
        now: Optional[int] = None,
    ) -> bool:
        return verify_signature(
            payload,
            signature_header,
            self.secret,
            tolerance_seconds=self.tolerance_seconds,
            now=now,
        )

    def construct_event(
        self,
        payload: Union[str, bytes],
        signature_header: Optional[str],
        *,
        now: Optional[int] = None,
    ) -> Dict[str, Any]:
        """Verify the signature and parse the JSON payload into a dictionary."""
        if not self.verify(payload, signature_header, now=now):
            raise WebhookSignatureError("Invalid webhook signature.")
        raw_text = _to_bytes(payload).decode("utf-8")
        try:
            data = json.loads(raw_text)
        except ValueError as err:
            raise ValidationError(f"Invalid webhook JSON payload: {err}") from err
        if not isinstance(data, dict):
            raise ValidationError("Webhook JSON payload must be an object.")
        return data
