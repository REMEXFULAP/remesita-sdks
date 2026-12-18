from __future__ import annotations

from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from pathlib import Path
import threading
import unittest
from typing import Any, Callable, Dict, List, Optional, Tuple
import urllib.parse

from remesita import (
    AuthenticationError,
    HttpRequest,
    HttpResponse,
    KycRequiredError,
    NotFoundError,
    PermissionError,
    RateLimitError,
    RemesitaClient,
    RemesitaError,
    TotpRequiredError,
    ValidationError,
    WebhookSignatureError,
    WebhookVerifier,
    calculate_merchant_amount,
    normalize_bearer_token,
    sign_payload,
    verify_signature,
)

VECTORS_PATH = (
    Path(__file__).resolve().parents[2] / "spec" / "fixtures" / "contract-vectors.json"
)
CONTRACT_VECTORS: Dict[str, Any] = json.loads(VECTORS_PATH.read_text(encoding="utf-8"))


class MockTransport:
    """Deterministic in-memory HTTP transport for unit tests."""

    def __init__(self, handler: Callable[[HttpRequest], HttpResponse]) -> None:
        self.handler = handler
        self.requests: List[HttpRequest] = []

    def __call__(self, req: HttpRequest) -> HttpResponse:
        self.requests.append(req)
        return self.handler(req)


def json_response(
    status_code: int,
    payload: Any,
    headers: Optional[Dict[str, str]] = None,
) -> HttpResponse:
    return HttpResponse(
        status_code=status_code,
        headers=headers or {"Content-Type": "application/json"},
        body=json.dumps(payload).encode("utf-8"),
    )


class RemesitaPythonSdkTests(unittest.TestCase):
    def test_base_url_defaults_and_strips_trailing_slash(self) -> None:
        default_client = RemesitaClient(access_token="tok")
        self.assertEqual(default_client.base_url, "https://api.remesita.com")

        custom_client = RemesitaClient(
            access_token="tok",
            base_url="https://sandbox.remesita.com///",
        )
        self.assertEqual(custom_client.base_url, "https://sandbox.remesita.com")

    def test_bearer_normalization_and_auth_prefixed_token_vector(self) -> None:
        vec = CONTRACT_VECTORS["auth_prefixed_token"]
        self.assertEqual(normalize_bearer_token(vec["serverAccessToken"]), vec["rawToken"])
        self.assertEqual(normalize_bearer_token("bearer   rms_live_abc123 "), "rms_live_abc123")
        self.assertEqual(normalize_bearer_token("Bearer Bearer rms_live_abc123"), "rms_live_abc123")

        def handler(req: HttpRequest) -> HttpResponse:
            path = urllib.parse.urlparse(req.url).path
            if path == "/rest/v1/auth":
                return json_response(200, {"accessToken": vec["serverAccessToken"]})
            return json_response(200, {"ok": True})

        transport = MockTransport(handler)
        client = RemesitaClient(
            api_key="rk_test",
            api_secret="rs_test",
            transport=transport,
        )
        client.account.get_balance()

        self.assertEqual(client.access_token, vec["rawToken"])
        self.assertEqual(len(transport.requests), 2)
        self.assertNotIn("Authorization", transport.requests[0].headers)
        self.assertEqual(
            transport.requests[1].headers["Authorization"],
            vec["expectedHeader"],
        )

        # Also test direct constructor & set_access_token normalization
        client2 = RemesitaClient(access_token=vec["serverAccessToken"], transport=transport)
        self.assertEqual(client2.access_token, vec["rawToken"])
        client2.account.get_profile()
        self.assertEqual(
            transport.requests[-1].headers["Authorization"],
            vec["expectedHeader"],
        )

    def test_all_24_operations_match_contract_vectors(self) -> None:
        observed_endpoints: List[Tuple[str, str]] = []

        def handler(req: HttpRequest) -> HttpResponse:
            parsed = urllib.parse.urlparse(req.url)
            path = parsed.path
            observed_endpoints.append((req.method, path))

            if req.method == "POST" and path == "/rest/v1/auth":
                return json_response(200, {"accessToken": "Bearer tok_1", "user": {"id": 1}})
            if req.method == "POST" and path == "/rest/v1/payment/initiate":
                return json_response(
                    200,
                    {"status": "processing", "order": "ORD-1", "feeAssumedBy": "payer"},
                )
            if req.method == "POST" and path == "/rest/v1/payment/authorization/init":
                return json_response(
                    203,
                    {"status": "2fa_required", "options": ["sms"], "paymentSession": "ps_1"},
                )
            if req.method == "POST" and path == "/rest/v1/wallet/transfer/usr_99":
                self.assertEqual(req.headers.get("x-totp-code"), "123456")
                self.assertEqual(req.headers.get("x-totp-seed"), "seed_abc")
                self.assertEqual(req.headers.get("x-transfer-autorization-code"), "auth_xyz")
                return json_response(200, {"status": "completed", "tid": "tx_1"})
            return json_response(200, {"ok": True, "path": path})

        transport = MockTransport(handler)
        client = RemesitaClient(api_key="k", api_secret="s", transport=transport)

        # 1. auth (1)
        client.auth.authenticate()
        # 2. account (6)
        client.account.get_profile()
        client.account.update_profile(name="Jane", gender="F", country_iso="US", phone="+15550100")
        client.account.list_businesses()
        client.account.lookup_user_by_code("REF123")
        client.account.get_balance()
        client.account.get_limits(locale="en")
        # 3. payment_links (3)
        client.payment_links.create("Order #1", business_unit_id="bu_1", amount=25.5, fee_assumed_by="payer")
        client.payment_links.list("bu_1", pg=1, pg_size=10)
        client.payment_links.delete("bu_1", "lnk_1")
        # 4. payment_auth (4)
        client.payment_auth.initiate("bu_1", "Direct charge", "WALLET_1", amount=50.0)
        client.payment_auth.init_authorization("bu_1", "WALLET_1", fee_assumed_by="collector")
        client.payment_auth.request_authorization_code("ps_1", "sms")
        client.payment_auth.validate_authorization("ps_1", "pat_1", "654321", recipient_account="WALLET_1")
        # 5. orders (5)
        client.orders.create(
            "bu_1",
            "SKU_1",
            100.0,
            "ACC_1",
            "Recipient Name",
            "+5355551234",
            payment_method="WALLET",
        )
        client.orders.get("ORD_REF_1")
        client.orders.calculate_budget("SKU_1", 100.0, business_unit_id="bu_1")
        client.orders.list_p2p(pg=2, pg_size=20, start="2026-01-01", end="2026-01-31")
        client.orders.list_delivery_zones("CU", currency="USD", sku="CUB_USD_CASH_DELIVERY")
        # 6. wallet (5)
        client.wallet.get()
        client.wallet.list_transactions(1, 25, currency="USD", q="coffee")
        client.wallet.export_transactions(format="csv", email="ops@example.com")
        client.wallet.transfer(
            "usr_99",
            15.0,
            memo="Lunch",
            speed="express",
            totp_code="123456",
            totp_seed="seed_abc",
            transfer_authorization_code="auth_xyz",
        )
        client.wallet.cancel_transfer("tx_1")

        self.assertEqual(len(observed_endpoints), 24)

        expected = []
        for ep in CONTRACT_VECTORS["endpoints"]:
            normalized_path = (
                ep["path"]
                .replace("{code}", "REF123")
                .replace("{businessUnitIdOrWallet}", "bu_1")
                .replace("{businessUnitId}", "bu_1")
                .replace("{id}", "lnk_1")
                .replace("{reference}", "ORD_REF_1")
                .replace("{iso2}", "CU")
                .replace("{pg}", "1")
                .replace("{pgSize}", "25")
                .replace("{uid}", "usr_99")
                .replace("{tid}", "tx_1")
            )
            expected.append((ep["method"], normalized_path))

        self.assertEqual(observed_endpoints, expected)

    def test_401_auto_refresh_retries_once(self) -> None:
        auth_calls = 0
        me_calls = 0

        def handler(req: HttpRequest) -> HttpResponse:
            nonlocal auth_calls, me_calls
            path = urllib.parse.urlparse(req.url).path
            if path == "/rest/v1/auth":
                auth_calls += 1
                return json_response(200, {"accessToken": f"Bearer fresh_token_{auth_calls}"})
            if path == "/rest/v1/me":
                me_calls += 1
                if req.headers.get("Authorization") == "Bearer stale_token":
                    return json_response(401, {"error": "Token expired"})
                return json_response(200, {"name": "Alice"})
            return json_response(404, {"error": "Unknown"})

        transport = MockTransport(handler)
        client = RemesitaClient(
            api_key="rk",
            api_secret="rs",
            access_token="Bearer stale_token",
            transport=transport,
        )
        profile = client.account.get_profile()
        self.assertEqual(profile["name"], "Alice")
        self.assertEqual(auth_calls, 1)
        self.assertEqual(me_calls, 2)
        self.assertEqual(client.access_token, "fresh_token_1")

        # Verify persistent 401 fails after a single re-auth retry
        def always_401(req: HttpRequest) -> HttpResponse:
            path = urllib.parse.urlparse(req.url).path
            if path == "/rest/v1/auth":
                return json_response(200, {"accessToken": "fresh_tok"})
            return json_response(401, {"error": "Still unauthorized"})

        client_fail = RemesitaClient(
            api_key="rk",
            api_secret="rs",
            access_token="stale",
            transport=MockTransport(always_401),
        )
        with self.assertRaises(AuthenticationError):
            client_fail.account.get_profile()

    def test_429_retry_after_backoff_and_exhaustion(self) -> None:
        attempts = 0
        sleeps: List[float] = []

        def handler(req: HttpRequest) -> HttpResponse:
            nonlocal attempts
            attempts += 1
            if attempts <= 2:
                return json_response(
                    429,
                    {"error": "Too many requests"},
                    headers={"Retry-After": "1.5"},
                )
            return json_response(200, {"balance": 100.0})

        client = RemesitaClient(
            access_token="tok",
            max_retries=3,
            transport=MockTransport(handler),
            sleeper=sleeps.append,
        )
        res = client.account.get_balance()
        self.assertEqual(res["balance"], 100.0)
        self.assertEqual(attempts, 3)
        self.assertEqual(sleeps, [1.5, 1.5])

        # Exhausted retries raise RateLimitError with retry_after
        sleeps_exhaust: List[float] = []

        def always_429(req: HttpRequest) -> HttpResponse:
            return json_response(429, {"error": "Slow down"}, headers={"Retry-After": "7"})

        client_exhaust = RemesitaClient(
            access_token="tok",
            max_retries=2,
            transport=MockTransport(always_429),
            sleeper=sleeps_exhaust.append,
        )
        with self.assertRaises(RateLimitError) as ctx:
            client_exhaust.account.get_balance()
        self.assertEqual(ctx.exception.retry_after, 7.0)
        self.assertEqual(sleeps_exhaust, [7.0, 7.0])

    def test_typed_errors_and_soft_200_errors(self) -> None:
        cases = [
            (400, {"error": "Bad amount"}, ValidationError),
            (422, {"error": "Unprocessable"}, ValidationError),
            (401, {"error": "Unauthorized"}, AuthenticationError),
            (403, {"error": "Forbidden"}, PermissionError),
            (403, {"error": "KYC needed", "code": "KYC_REQUIRED"}, KycRequiredError),
            (404, {"error": "Missing"}, NotFoundError),
            (511, {"error": "TOTP needed"}, TotpRequiredError),
            (500, {"error": "Server failure"}, RemesitaError),
            (200, {"success": False, "error": "Soft failure"}, RemesitaError),
            (200, {"success": False, "error": "KYC gate", "code": "KYC_REQUIRED"}, KycRequiredError),
        ]

        for status_code, payload, expected_exc in cases:
            with self.subTest(status_code=status_code, payload=payload):
                client = RemesitaClient(
                    access_token="tok",
                    max_retries=0,
                    transport=MockTransport(lambda _req, sc=status_code, pl=payload: json_response(sc, pl)),
                )
                with self.assertRaises(expected_exc) as ctx:
                    client.orders.calculate_budget("SKU_1", 10.0)
                self.assertIsInstance(ctx.exception, RemesitaError)
                self.assertEqual(ctx.exception.status_code, status_code)

    def test_payment_auth_initiate_fee_assumed_by_normalization(self) -> None:
        def handler(req: HttpRequest) -> HttpResponse:
            return json_response(
                200,
                {
                    "status": "processing",
                    "order": "ORD-99",
                    "feeAassumedBy": "collector",
                },
            )

        client = RemesitaClient(access_token="tok", transport=MockTransport(handler))
        res = client.payment_auth.initiate("bu_1", "Test", "WALLET_1", amount=20.0)
        self.assertEqual(res["feeAssumedBy"], "collector")

    def test_calculate_merchant_amount(self) -> None:
        self.assertEqual(calculate_merchant_amount(100.0, 3.5, 0.30), 103.94)
        self.assertEqual(RemesitaClient.calculate_merchant_amount(50.0, 0.0, 0.0), 50.0)
        with self.assertRaises(ValidationError):
            calculate_merchant_amount(-10.0, 3.5, 0.0)
        with self.assertRaises(ValidationError):
            calculate_merchant_amount(10.0, 100.0, 0.0)

    def test_webhook_hmac_contract_vectors(self) -> None:
        vec = CONTRACT_VECTORS["webhook_hmac"]
        secret = vec["secret"]
        payload = vec["payload"]
        ts = vec["timestamp"]

        self.assertEqual(sign_payload(payload, secret), vec["rawHex"])
        self.assertEqual(sign_payload(payload, secret, timestamp=ts), vec["expectedHeader"])

        # Raw hex verification
        self.assertTrue(verify_signature(payload, vec["rawHex"], secret))
        self.assertTrue(verify_signature(payload.encode("utf-8"), vec["rawHex"].upper(), secret))

        # Stamped verification within tolerance
        self.assertTrue(
            verify_signature(
                payload,
                vec["expectedHeader"],
                secret,
                tolerance_seconds=300,
                now=ts + 120,
            )
        )
        # Replay tolerance rejection
        self.assertFalse(
            verify_signature(
                payload,
                vec["expectedHeader"],
                secret,
                tolerance_seconds=300,
                now=ts + 301,
            )
        )
        # Tampered payload or wrong secret rejected
        self.assertFalse(verify_signature(payload + " ", vec["expectedHeader"], secret, now=ts))
        self.assertFalse(verify_signature(payload, vec["expectedHeader"], "wrong_secret", now=ts))
        self.assertFalse(verify_signature(payload, "t=abc,v1=" + vec["stampedHex"], secret, now=ts))

        # WebhookVerifier helper
        verifier = WebhookVerifier(secret, tolerance_seconds=300)
        event = verifier.construct_event(payload, vec["expectedHeader"], now=ts)
        self.assertEqual(event["reference"], "RM123456")
        with self.assertRaises(WebhookSignatureError):
            verifier.construct_event(payload, "bad_sig", now=ts)

    def test_default_urllib_transport_roundtrip(self) -> None:
        class Handler(BaseHTTPRequestHandler):
            def do_GET(self) -> None:
                if self.path == "/rest/v1/balance":
                    body = json.dumps({"available": 42.5}).encode("utf-8")
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(body)))
                    self.end_headers()
                    self.wfile.write(body)
                    return
                body = json.dumps({"error": "Not found"}).encode("utf-8")
                self.send_response(404)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, format: str, *args: Any) -> None:
                return

        server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        port = server.server_address[1]
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            client = RemesitaClient(
                access_token="Bearer live_tok",
                base_url=f"http://127.0.0.1:{port}",
                timeout=5.0,
            )
            self.assertEqual(client.account.get_balance()["available"], 42.5)
            with self.assertRaises(NotFoundError):
                client.orders.get("MISSING")
        finally:
            server.shutdown()
            server.server_close()
            thread.join(timeout=2.0)


if __name__ == "__main__":
    unittest.main()
