<p>
  <a href="../README.md">← All SDKs</a> · <strong>🇺🇸 English</strong> · 🇪🇸 <a href="./README.es.md">Español</a>
</p>

# Remesita Python SDK (`remesita-sdk`)

![Python](https://img.shields.io/badge/Python-%3E%3D%203.9-3776AB?style=flat-square)
![Dependencies](https://img.shields.io/badge/Runtime%20Dependencies-Zero%20(stdlib%20only)-29E3B5?style=flat-square)

Official zero-dependency Python SDK (`Python >= 3.9`, standard library only) for the Remesita REST API.

---

## Installation

### From GitHub Monorepo (available today)

```bash
pip install "git+https://github.com/REMEXFULAP/remesita-sdks.git#subdirectory=python"
```

Or in editable mode from a local clone:

```bash
cd python
pip install -e .
```

---

## Configuration

```python
import os
from remesita import RemesitaClient

client = RemesitaClient(
    api_key=os.environ["REMESITA_API_KEY"],
    api_secret=os.environ["REMESITA_API_SECRET"],
)
```

| Parameter | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `base_url` | `str` | `"https://api.remesita.com"` | API origin (trailing slashes stripped automatically). |
| `api_key` | `Optional[str]` | `None` | Business API key for lazy auth and automatic `401` refresh. |
| `api_secret` | `Optional[str]` | `None` | Business API secret paired with `api_key`. |
| `access_token` | `Optional[str]` | `None` | Pre-issued Bearer token (`Bearer ` prefix normalized automatically). |
| `timeout` | `float` | `30.0` | HTTP request timeout in seconds. |
| `max_retries` | `int` | `2` | Bounded `429` retries honoring `Retry-After`. |
| `transport` | `Optional[Transport]` | `urllib` transport | Custom HTTP handler for frameworks or tests. |
| `sleeper` | `Optional[Sleeper]` | `time.sleep` | Custom sleep function for deterministic tests. |

---

## Integration Recipes

### 1. Account, Balances & Limits

```python
profile = client.account.get_profile()
businesses = client.account.list_businesses()
balance = client.account.get_balance()
limits = client.account.get_limits(locale="en")
```

### 2. Hosted Checkout (Payment Links)

```python
link = client.payment_links.create(
    "Order #1042",
    business_unit_id="bu_123",
    amount=49.99,
    fee_assumed_by="payer",
    ipn_url="https://merchant.example.com/webhooks/remesita",
    success_url="https://merchant.example.com/checkout/success",
    cancel_url="https://merchant.example.com/checkout/cancel",
)
print(link["link"])
```

### 3. Reusable 2-Step Payer Authorization

```python
init = client.payment_auth.init_authorization(
    business_unit_id="bu_123",
    account="+5351234567",
    fee_assumed_by="collector",
)

req = client.payment_auth.request_authorization_code(
    payment_session=init["paymentSession"],
    channel="whatsapp",
)

client.payment_auth.validate_authorization(
    payment_session=init["paymentSession"],
    payment_authorization_token=req["paymentAuthorizationToken"],
    code="654321",
)

charge = client.payment_auth.initiate(
    business_unit_id="bu_123",
    concept="Subscription Renewal",
    account="+5351234567",
    amount=25.00,
    payment_authorization_token=req["paymentAuthorizationToken"],
)
```

### 4. Orders, Budget Quotes & Delivery Zones

```python
quote = client.orders.calculate_budget(
    sku="CASH_CUP",
    recipient_amount=5000,
    recipient_iso="CU",
)

zones = client.orders.list_delivery_zones("CU", currency="USD")
order = client.orders.create(
    business_unit_id="bu_123",
    sku="CASH_CUP",
    recipient_amount=100.0,
    recipient_account="9200000000000000",
    recipient_name="Ana Perez",
    recipient_phone="+5351234567",
    reference="ORD202612180001",
)
status = client.orders.get("ORD202612180001")
```

### 5. Wallet Transfers with `511` TOTP Step-Up

```python
from remesita import TotpRequiredError

try:
    client.wallet.transfer("uid_target", 25.0, memo="Partner payout")
except TotpRequiredError:
    client.wallet.transfer(
        "uid_target",
        25.0,
        memo="Partner payout",
        totp_code="123456",
    )
```

### 6. Fee Calculation Helper

```python
from remesita import calculate_merchant_amount

gross = calculate_merchant_amount(100.0, fee_percentage=3.5, fixed_fee=0.30)
```

### 7. Webhook Verification & Error Handling

```python
import os
from remesita import WebhookSignatureError, WebhookVerifier

verifier = WebhookVerifier(os.environ["REMESITA_WEBHOOK_SECRET"], tolerance_seconds=300)

try:
    event = verifier.construct_event(raw_body, request_headers["X-Remesita-Signature"])
except WebhookSignatureError:
    raise ValueError("Invalid Remesita webhook signature")
```

All HTTP errors and soft-200 `{ "success": false }` responses raise subclasses of `RemesitaError`: `ValidationError` (`400/422`), `AuthenticationError` (`401`), `PermissionError` (`403`), `KycRequiredError` (`403 KYC_REQUIRED`), `NotFoundError` (`404`), `ConflictError` (`409`), `RateLimitError` (`429`, `.retry_after`), `TotpRequiredError` (`511`), and `WebhookSignatureError`.

---

## Complete API Reference (24 Operations)

See the [24-Endpoint Cross-SDK Matrix](../docs/en/endpoints-reference.md):

- **`client.auth`**: `authenticate()`
- **`client.account`**: `get_profile()`, `update_profile()`, `list_businesses()`, `lookup_user_by_code()`, `get_balance()`, `get_limits()`
- **`client.payment_links`**: `create()`, `list()`, `delete()`
- **`client.payment_auth`**: `initiate()`, `init_authorization()`, `request_authorization_code()`, `validate_authorization()`
- **`client.orders`**: `create()`, `get()`, `calculate_budget()`, `list_p2p()`, `list_delivery_zones()`
- **`client.wallet`**: `get()`, `list_transactions()`, `export_transactions()`, `transfer()`, `cancel_transfer()`

---

## Running Tests

```bash
PYTHONPATH=src python3 -m unittest discover -s tests -v
```
