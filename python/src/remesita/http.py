from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timezone
import email.utils
import json
import threading
import time
from typing import Any, Callable, Dict, Mapping, Optional, Tuple
import urllib.error
import urllib.parse
import urllib.request

from .errors import (
    AuthenticationError,
    NetworkError,
    RemesitaError,
    error_from_response,
)

DEFAULT_BASE_URL = "https://api.remesita.com"
DEFAULT_TIMEOUT = 30.0
DEFAULT_MAX_RETRIES = 3
SDK_USER_AGENT = "remesita-sdk-python/1.0.0"


@dataclass
class HttpRequest:
    """Normalized outgoing HTTP request passed to the transport layer."""

    method: str
    url: str
    headers: Dict[str, str] = field(default_factory=dict)
    body: Optional[bytes] = None
    timeout: float = DEFAULT_TIMEOUT


@dataclass
class HttpResponse:
    """Normalized HTTP response returned by the transport layer."""

    status_code: int
    headers: Dict[str, str] = field(default_factory=dict)
    body: bytes = b""


Transport = Callable[[HttpRequest], HttpResponse]
Sleeper = Callable[[float], None]


def normalize_bearer_token(token: Optional[str]) -> Optional[str]:
    """Strip any leading case-insensitive 'Bearer ' prefix and surrounding whitespace."""
    if token is None:
        return None
    cleaned = token.strip()
    while cleaned[:7].lower() == "bearer ":
        cleaned = cleaned[7:].strip()
    if cleaned.lower() == "bearer":
        return None
    return cleaned or None


def parse_retry_after(headers: Mapping[str, str]) -> Optional[float]:
    """Parse a Retry-After header (seconds or HTTP-date) into delay seconds."""
    raw_value: Optional[str] = None
    for key, value in headers.items():
        if key.lower() == "retry-after":
            raw_value = str(value).strip()
            break
    if not raw_value:
        return None
    try:
        seconds = float(raw_value)
        return max(0.0, seconds)
    except ValueError:
        pass
    try:
        dt = email.utils.parsedate_to_datetime(raw_value)
        if dt.tzinfo is None:
            dt = dt.replace(tzinfo=timezone.utc)
        delta = (dt - datetime.now(timezone.utc)).total_seconds()
        return max(0.0, delta)
    except (TypeError, ValueError, OverflowError):
        return None


def default_transport(req: HttpRequest) -> HttpResponse:
    """Execute an HTTP request using Python's standard library urllib.request."""
    request = urllib.request.Request(
        url=req.url,
        data=req.body,
        headers=dict(req.headers),
        method=req.method.upper(),
    )
    try:
        with urllib.request.urlopen(request, timeout=req.timeout) as resp:
            raw_body = resp.read()
            resp_headers = {k: v for k, v in resp.headers.items()}
            return HttpResponse(
                status_code=int(resp.getcode()),
                headers=resp_headers,
                body=raw_body,
            )
    except urllib.error.HTTPError as err:
        raw_body = b""
        try:
            raw_body = err.read()
        except Exception:
            pass
        resp_headers = {k: v for k, v in err.headers.items()} if err.headers else {}
        return HttpResponse(
            status_code=int(err.code),
            headers=resp_headers,
            body=raw_body,
        )
    except (urllib.error.URLError, TimeoutError, OSError) as err:
        raise NetworkError(f"Network request failed: {err}") from err


def _decode_json_body(raw_body: bytes) -> Tuple[Any, Optional[str]]:
    if not raw_body:
        return {}, None
    text = raw_body.decode("utf-8", errors="replace").strip()
    if not text:
        return {}, None
    try:
        return json.loads(text), text
    except ValueError:
        return None, text


class HttpClient:
    """Low-level HTTP client handling auth, bearer normalization, 401 refresh, and 429 retries."""

    def __init__(
        self,
        *,
        api_key: Optional[str] = None,
        api_secret: Optional[str] = None,
        access_token: Optional[str] = None,
        base_url: str = DEFAULT_BASE_URL,
        timeout: float = DEFAULT_TIMEOUT,
        max_retries: int = DEFAULT_MAX_RETRIES,
        transport: Optional[Transport] = None,
        sleeper: Optional[Sleeper] = None,
        user_agent: str = SDK_USER_AGENT,
    ) -> None:
        self.base_url = (base_url or DEFAULT_BASE_URL).strip().rstrip("/")
        self.api_key = api_key
        self.api_secret = api_secret
        self._access_token: Optional[str] = normalize_bearer_token(access_token)
        self.timeout = float(timeout)
        self.max_retries = max(0, int(max_retries))
        self.transport: Transport = transport or default_transport
        self.sleeper: Sleeper = sleeper or time.sleep
        self.user_agent = user_agent
        self._auth_lock = threading.Lock()

    @property
    def access_token(self) -> Optional[str]:
        return self._access_token

    def set_access_token(self, token: Optional[str]) -> Optional[str]:
        """Normalize and store an access token."""
        with self._auth_lock:
            self._access_token = normalize_bearer_token(token)
            return self._access_token

    def _has_credentials(self) -> bool:
        return bool(self.api_key and self.api_secret)

    def authenticate(
        self,
        api_key: Optional[str] = None,
        api_secret: Optional[str] = None,
    ) -> Dict[str, Any]:
        """Authenticate against POST /rest/v1/auth and store the normalized access token."""
        with self._auth_lock:
            return self._authenticate_locked(api_key=api_key, api_secret=api_secret)

    def _authenticate_locked(
        self,
        api_key: Optional[str] = None,
        api_secret: Optional[str] = None,
    ) -> Dict[str, Any]:
        key = api_key if api_key is not None else self.api_key
        secret = api_secret if api_secret is not None else self.api_secret
        if not key or not secret:
            raise AuthenticationError(
                "api_key and api_secret are required to authenticate.",
                status_code=401,
            )

        data = self.request(
            "POST",
            "/rest/v1/auth",
            json_body={"api_key": key, "api_secret": secret},
            requires_auth=False,
        )
        if not isinstance(data, dict):
            raise AuthenticationError(
                "Unexpected authentication response format.",
                status_code=401,
            )

        raw_token = data.get("accessToken") or data.get("access_token")
        if raw_token is not None:
            normalized = normalize_bearer_token(str(raw_token))
            self._access_token = normalized
            if "accessToken" in data and normalized is not None:
                data["accessToken"] = normalized
        return data

    def _ensure_token(self) -> Optional[str]:
        if self._access_token:
            return self._access_token
        if not self._has_credentials():
            raise AuthenticationError(
                "Authentication required: provide access_token or api_key and api_secret.",
                status_code=401,
            )
        with self._auth_lock:
            if not self._access_token:
                self._authenticate_locked()
            return self._access_token

    def _build_url(self, path: str, params: Optional[Mapping[str, Any]] = None) -> str:
        clean_path = path if path.startswith("/") else f"/{path}"
        url = f"{self.base_url}{clean_path}"
        if params:
            encoded_pairs = []
            for key, value in params.items():
                if value is None:
                    continue
                if isinstance(value, bool):
                    encoded_pairs.append((key, "true" if value else "false"))
                else:
                    encoded_pairs.append((key, str(value)))
            if encoded_pairs:
                url = f"{url}?{urllib.parse.urlencode(encoded_pairs)}"
        return url

    def request(
        self,
        method: str,
        path: str,
        *,
        params: Optional[Mapping[str, Any]] = None,
        json_body: Optional[Any] = None,
        headers: Optional[Mapping[str, str]] = None,
        requires_auth: bool = True,
    ) -> Any:
        """Execute an API request with auth, 401 refresh retry, 429 Retry-After backoff, and typed errors."""
        http_method = method.upper()
        url = self._build_url(path, params)

        body_bytes: Optional[bytes] = None
        if json_body is not None:
            body_bytes = json.dumps(json_body).encode("utf-8")

        auth_retried = False
        rate_limit_attempt = 0

        while True:
            token_used: Optional[str] = None
            req_headers: Dict[str, str] = {
                "Accept": "application/json",
                "User-Agent": self.user_agent,
            }
            if body_bytes is not None:
                req_headers["Content-Type"] = "application/json"
            if headers:
                for k, v in headers.items():
                    if v is not None and k.lower() != "authorization":
                        req_headers[k] = str(v)

            if requires_auth:
                token_used = self._ensure_token()
                if token_used:
                    req_headers["Authorization"] = f"Bearer {token_used}"

            http_req = HttpRequest(
                method=http_method,
                url=url,
                headers=req_headers,
                body=body_bytes,
                timeout=self.timeout,
            )
            resp = self.transport(http_req)
            status = int(resp.status_code)
            parsed, raw_text = _decode_json_body(resp.body)
            payload_dict = parsed if isinstance(parsed, dict) else None

            if status == 401 and requires_auth and not auth_retried and self._has_credentials():
                auth_retried = True
                with self._auth_lock:
                    if self._access_token == token_used or not self._access_token:
                        self._authenticate_locked()
                continue

            if status == 429:
                retry_after = parse_retry_after(resp.headers)
                if rate_limit_attempt < self.max_retries:
                    delay = retry_after if retry_after is not None else 0.5 * (2**rate_limit_attempt)
                    rate_limit_attempt += 1
                    self.sleeper(delay)
                    continue
                raise error_from_response(
                    status,
                    payload_dict,
                    fallback_message=raw_text or "Rate limit exceeded (HTTP 429)",
                    retry_after=retry_after,
                )

            if 200 <= status < 300:
                if isinstance(parsed, dict) and parsed.get("success") is False:
                    raise error_from_response(status, parsed)
                if parsed is not None:
                    return parsed
                return raw_text if raw_text is not None else {}

            fallback = raw_text if raw_text else f"Remesita API error (HTTP {status})"
            raise error_from_response(status, payload_dict, fallback_message=fallback)
