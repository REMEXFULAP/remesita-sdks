# Remesita Python SDK (`remesita-sdk`)

Official, zero-dependency Python SDK for the Remesita REST API (`Python >= 3.9`).

## Installation

```bash
pip install remesita-sdk
```

For local development from the monorepo:

```bash
cd python
pip install -e .
```

## Quick Start

```python
import os
from remesita import RemesitaClient

client = RemesitaClient(
    api_key=os.environ["REMESITA_API_KEY"],
    api_secret=os.environ["REMESITA_API_SECRET"],
)

# Lazily authenticates on first call and normalizes Bearer prefixes
profile = client.account.get_profile()
balance = client.account.get_balance()

# Create a hosted checkout payment link
link = client.payment_links.create(
    "Order #1042",
    business_unit_id="bu_123",
    amount=49.99,
    fee_assumed_by="payer",
    ipn_url="https://merchant.example.com/webhooks/remesita",
)
```

## Resource Coverage (All 24 Endpoints)

- `client.auth`: `authenticate()`
- `client.account`: `get_profile()`, `update_profile()`, `list_businesses()`, `lookup_user_by_code()`, `get_balance()`, `get_limits()`
- `client.payment_links`: `create()`, `list()`, `delete()`
- `client.payment_auth`: `initiate()`, `init_authorization()`, `request_authorization_code()`, `validate_authorization()`
- `client.orders`: `create()`, `get()`, `calculate_budget()`, `list_p2p()`, `list_delivery_zones()`
- `client.wallet`: `get()`, `list_transactions()`, `export_transactions()`, `transfer()`, `cancel_transfer()`

## Fee Calculation Helper

```python
from remesita import calculate_merchant_amount

gross = calculate_merchant_amount(100.0, fee_percentage=3.5, fixed_fee=0.30)
```

## Webhook Signature Verification

```python
from remesita import WebhookVerifier, verify_signature

verifier = WebhookVerifier(os.environ["REMESITA_WEBHOOK_SECRET"])
is_valid = verifier.verify(raw_body, request_headers["X-Remesita-Signature"])

# Or construct and verify the parsed JSON event in one step:
event = verifier.construct_event(raw_body, request_headers["X-Remesita-Signature"])
```

Supports both timestamped headers (`t=<ts>,v1=<hex>` signed over `<ts>.<rawBody>`) with replay tolerance and raw hex digests (`<hex>` signed over `<rawBody>`), using constant-time comparison.

## Error Handling

All HTTP error responses and soft-200 `{ "success": false, "error": ... }` envelopes raise typed subclasses of `RemesitaError`:

- `ValidationError` (`400`, `422`)
- `AuthenticationError` (`401`)
- `PermissionError` (`403`)
- `KycRequiredError` (`403` with `code == "KYC_REQUIRED"`)
- `NotFoundError` (`404`)
- `ConflictError` (`409`)
- `RateLimitError` (`429`, includes `.retry_after`)
- `TotpRequiredError` (`511`)

## Running Tests

```bash
PYTHONPATH=src python3 -m unittest discover -s tests -v
```
