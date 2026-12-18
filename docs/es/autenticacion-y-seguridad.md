<p>
  <a href="../../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="../en/authentication-and-security.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# Autenticación, Seguridad y Límites de Tasa

Mantén tus credenciales exclusivamente en el servidor, aprovecha la renovación automática de tokens Bearer y gestiona los desafíos TOTP (`511`) correctamente.

---

## 1. Obtención de Credenciales API

1. Crea y verifica una cuenta Remesita completando el proceso de **verificación de identidad (KYC)**.
2. Activa **2FA mediante TOTP** en tu cuenta (obligatorio para revelar secretos de API).
3. Ingresa a [Remesita Business → Configuración de Desarrollador](https://remesita.com/business/developer) para obtener:
   - `REMESITA_API_KEY`
   - `REMESITA_API_SECRET`
   - `REMESITA_WEBHOOK_SECRET` (utilizado para validar firmas HMAC de webhooks IPN)

> [!IMPORTANT]
> **El requisito KYC se valida en la API y en el Portal de Desarrolladores.** Las cuentas sin KYC verificado reciben HTTP `403` con `code: "KYC_REQUIRED"`, mapeado a `KycRequiredException` / `KycRequiredError`.

---

## 2. Modos de Autenticación en los 6 SDKs

| Modo | Cuándo Usarlo | Comportamiento |
| :--- | :--- | :--- |
| **`apiKey` + `apiSecret`** *(recomendado)* | Backends, workers, microservicios | Llama automáticamente a `POST /rest/v1/auth` en la primera petición, almacena el token en memoria y lo renueva una vez ante HTTP `401`. |
| **`accessToken`** | Tareas puntuales con JWT emitido | Omite `POST /rest/v1/auth`. Elimina cualquier prefijo redundante `Bearer ` antes de enviar el encabezado. |
| **Llamadas sin token** | Consultas públicas de catálogo | `orders.deliveryZones(...)` no envía `Authorization` porque `GET /rest/v1/operation/delivery-zone/{iso2}` es público. |

### Normalización de Tokens Bearer

Cuando `POST /rest/v1/auth` devuelve `{ "accessToken": "Bearer rms_live_..." }`, los 6 SDKs limpian el prefijo duplicado y envían un encabezado limpio:

```http
Authorization: Bearer rms_live_...
```

---

## 3. Control de Tasa (`429 Retry-After`)

Todos los SDKs implementan reintentos acotados ante HTTP `429`:

- Interpretan encabezados `Retry-After` en segundos o fechas HTTP.
- Reintentan hasta `maxRetries` veces (por defecto `2`).
- Lanzan `RateLimitException` / `RateLimitError` (exponiendo el tiempo de espera `retryAfter`) únicamente cuando se agotan los reintentos.

---

## 4. Verificación Step-Up TOTP (`511`)

Las transferencias entre wallets (`POST /rest/v1/wallet/transfer/{uid}`) pueden requerir verificación TOTP devolviendo HTTP `511` (`TotpRequiredException` / `TotpRequiredError`). Envía el código de 6 dígitos así:

- **PHP**: `$client->wallet->transfer($uid, ['amount' => 25, 'memo' => '...'], ['x-totp-code' => '123456'])`
- **TypeScript**: `client.wallet.transfer(uid, { amount: 25, memo: '...' }, { 'x-totp-code': '123456' })`
- **Python**: `client.wallet.transfer(uid, 25.0, memo="...", totp_code="123456")`
- **Go**: `client.Wallet.Transfer(ctx, uid, remesita.WalletTransferRequest{Amount: 25, Memo: "...", TotpCode: "123456"})`
- **Dart**: `client.wallet.transfer(uid, amount: 25.0, memo: '...', totpCode: '123456')`
- **C#**: `client.Wallet.TransferAsync(uid, 25m, memo: "...", totpCode: "123456")`

---

## 5. Lista de Verificación en Producción

- [ ] Guardar `REMESITA_API_KEY`, `REMESITA_API_SECRET` y `REMESITA_WEBHOOK_SECRET` únicamente en variables de entorno del servidor o gestor de secretos.
- [ ] Verificar cada webhook entrante con `WebhookVerifier` usando los **bytes crudos sin parsear** del cuerpo HTTP.
- [ ] Generar valores `reference` únicos e idempotentes (5 a 30 caracteres alfanuméricos, nunca iniciando con `OID`) al llamar `orders.create(...)`.
- [ ] Nunca enviar números telefónicos ni tarjetas ficticias de prueba contra `https://api.remesita.com`.
- [ ] Manejar `KycRequiredException` (`403`) y `TotpRequiredException` (`511`) de forma explícita sin reintentar en bucle.
