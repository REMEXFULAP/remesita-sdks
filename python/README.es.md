<p>
  <a href="../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="./README.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# SDK Oficial de Remesita para Python (`remesita-sdk`)

![Python](https://img.shields.io/badge/Python-%3E%3D%203.9-3776AB?style=flat-square)
![Dependencias](https://img.shields.io/badge/Dependencias%20de%20Runtime-Cero%20(solo%20stdlib)-29E3B5?style=flat-square)

SDK oficial sin dependencias externas para la API REST de Remesita (`Python >= 3.9`, usando únicamente la biblioteca estándar).

---

## Instalación

### Desde el Monorepo en GitHub

```bash
pip install "git+https://github.com/REMEXFULAP/remesita-sdks.git#subdirectory=python"
```

O en modo editable desde una copia local:

```bash
cd python
pip install -e .
```

---

## Configuración

```python
import os
from remesita import RemesitaClient

client = RemesitaClient(
    api_key=os.environ["REMESITA_API_KEY"],
    api_secret=os.environ["REMESITA_API_SECRET"],
)
```

| Parámetro | Tipo | Valor por Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `base_url` | `str` | `"https://api.remesita.com"` | URL base de la API (normaliza barras finales). |
| `api_key` | `Optional[str]` | `None` | Clave API para autenticación automática y renovación ante `401`. |
| `api_secret` | `Optional[str]` | `None` | Secreto API asociado a `api_key`. |
| `access_token` | `Optional[str]` | `None` | Token JWT preemitido (`Bearer ` duplicado se limpia automáticamente). |
| `timeout` | `float` | `30.0` | Tiempo límite de petición en segundos. |
| `max_retries` | `int` | `2` | Reintentos acotados ante HTTP `429` respetando `Retry-After`. |
| `transport` | `Optional[Transport]` | `urllib` | Transporte HTTP intercambiable para frameworks o tests. |
| `sleeper` | `Optional[Sleeper]` | `time.sleep` | Función de espera inyectable para pruebas deterministas. |

---

## Ejemplos de Integración

### 1. Cuenta, Saldos y Límites

```python
profile = client.account.get_profile()
businesses = client.account.list_businesses()
balance = client.account.get_balance()
limits = client.account.get_limits(locale="es")
```

### 2. Checkout Alojado (Enlaces de Pago)

```python
link = client.payment_links.create(
    "Orden #1042",
    business_unit_id="bu_123",
    amount=49.99,
    fee_assumed_by="payer",
    ipn_url="https://comercio.ejemplo.com/webhooks/remesita",
    success_url="https://comercio.ejemplo.com/checkout/exito",
    cancel_url="https://comercio.ejemplo.com/checkout/cancelado",
)
print(link["link"])
```

### 3. Autorización Reutilizable en 2 Pasos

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
    concept="Renovación de suscripción",
    account="+5351234567",
    amount=25.00,
    payment_authorization_token=req["paymentAuthorizationToken"],
)
```

### 4. Órdenes, Presupuestos y Zonas de Entrega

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
    recipient_name="Ana Pérez",
    recipient_phone="+5351234567",
    reference="ORD202612180001",
)
status = client.orders.get("ORD202612180001")
```

### 5. Transferencias Wallet con Verificación TOTP (`511`)

```python
from remesita import TotpRequiredError

try:
    client.wallet.transfer("uid_destino", 25.0, memo="Pago asociado")
except TotpRequiredError:
    client.wallet.transfer(
        "uid_destino",
        25.0,
        memo="Pago asociado",
        totp_code="123456",
    )
```

### 6. Cálculo Local de Comisiones

```python
from remesita import calculate_merchant_amount

gross = calculate_merchant_amount(100.0, fee_percentage=3.5, fixed_fee=0.30)
```

### 7. Verificación de Webhooks y Errores Tipados

```python
import os
from remesita import WebhookSignatureError, WebhookVerifier

verifier = WebhookVerifier(os.environ["REMESITA_WEBHOOK_SECRET"], tolerance_seconds=300)

try:
    event = verifier.construct_event(raw_body, request_headers["X-Remesita-Signature"])
except WebhookSignatureError:
    raise ValueError("Firma de webhook Remesita inválida")
```

Todos los errores HTTP y respuestas `{ "success": false }` lanzan subclases de `RemesitaError`: `ValidationError` (`400/422`), `AuthenticationError` (`401`), `PermissionError` (`403`), `KycRequiredError` (`403 KYC_REQUIRED`), `NotFoundError` (`404`), `ConflictError` (`409`), `RateLimitError` (`429`, `.retry_after`), `TotpRequiredError` (`511`) y `WebhookSignatureError`.

---

## Cobertura Completa (24 Operaciones)

Consulta la [Matriz de Referencia por Lenguaje](../docs/es/referencia-endpoints.md):

- **`client.auth`**: `authenticate()`
- **`client.account`**: `get_profile()`, `update_profile()`, `list_businesses()`, `lookup_user_by_code()`, `get_balance()`, `get_limits()`
- **`client.payment_links`**: `create()`, `list()`, `delete()`
- **`client.payment_auth`**: `initiate()`, `init_authorization()`, `request_authorization_code()`, `validate_authorization()`
- **`client.orders`**: `create()`, `get()`, `calculate_budget()`, `list_p2p()`, `list_delivery_zones()`
- **`client.wallet`**: `get()`, `list_transactions()`, `export_transactions()`, `transfer()`, `cancel_transfer()`

---

## Pruebas

```bash
PYTHONPATH=src python3 -m unittest discover -s tests -v
```
