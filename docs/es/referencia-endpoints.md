<p>
  <a href="../../README.es.md">← Todos los SDKs</a> · 🇺🇸 <a href="../en/endpoints-reference.md">English</a> · <strong>🇪🇸 Español</strong>
</p>

# Matriz Completa de 24 Endpoints por SDK

Contrato canónico: [`spec/openapi.json`](../../spec/openapi.json). URL base: `https://api.remesita.com`.

| # | Endpoint HTTP | PHP | TypeScript | Python | Go | Dart | C# |
| :---: | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | `POST /rest/v1/auth` | `auth->authenticate()` | `auth.authenticate()` | `auth.authenticate()` | `Auth.Authenticate()` | `auth.authenticate()` | `Auth.AuthenticateAsync()` |
| 2 | `GET /rest/v1/me` | `account->me()` | `account.me()` | `account.get_profile()` | `Account.GetProfile()` | `account.getProfile()` | `Account.GetProfileAsync()` |
| 3 | `PATCH /rest/v1/me` | `account->updateProfile()` | `account.updateProfile()` | `account.update_profile()` | `Account.UpdateProfile()` | `account.updateProfile()` | `Account.UpdateProfileAsync()` |
| 4 | `GET /rest/v1/business` | `account->listBusinesses()` | `account.listBusinesses()` | `account.list_businesses()` | `Account.ListBusinesses()` | `account.listBusinesses()` | `Account.ListBusinessesAsync()` |
| 5 | `GET /rest/v1/user/lookup-code/{code}` | `account->lookupCode()` | `account.lookupCode()` | `account.lookup_user_by_code()` | `Account.LookupUserByCode()` | `account.lookupByCode()` | `Account.LookupByCodeAsync()` |
| 6 | `GET /rest/v1/balance` | `account->balance()` | `account.balance()` | `account.get_balance()` | `Account.GetBalance()` | `account.getBalance()` | `Account.GetBalanceAsync()` |
| 7 | `GET /rest/v1/limits` | `account->limits()` | `account.limits()` | `account.get_limits()` | `Account.GetLimits()` | `account.getLimits()` | `Account.GetLimitsAsync()` |
| 8 | `POST /rest/v1/payment-link` | `paymentLinks->create()` | `paymentLinks.create()` | `payment_links.create()` | `PaymentLinks.Create()` | `paymentLinks.create()` | `PaymentLinks.CreateAsync()` |
| 9 | `GET /rest/v1/payment/{businessUnitIdOrWallet}/links` | `paymentLinks->list()` | `paymentLinks.list()` | `payment_links.list()` | `PaymentLinks.List()` | `paymentLinks.list()` | `PaymentLinks.ListAsync()` |
| 10 | `DELETE /rest/v1/payment/{businessUnitId}/link/{id}` | `paymentLinks->delete()` | `paymentLinks.delete()` | `payment_links.delete()` | `PaymentLinks.Delete()` | `paymentLinks.delete()` | `PaymentLinks.DeleteAsync()` |
| 11 | `POST /rest/v1/payment/initiate` | `paymentAuth->initiate()` | `paymentAuth.initiate()` | `payment_auth.initiate()` | `PaymentAuth.Initiate()` | `paymentAuth.initiate()` | `PaymentAuth.InitiateAsync()` |
| 12 | `POST /rest/v1/payment/authorization/init` | `paymentAuth->initAuthorization()` | `paymentAuth.initAuthorization()` | `payment_auth.init_authorization()` | `PaymentAuth.InitAuthorization()` | `paymentAuth.initAuthorization()` | `PaymentAuth.InitAuthorizationAsync()` |
| 13 | `POST /rest/v1/payment/authorization/request` | `paymentAuth->requestCode()` | `paymentAuth.requestCode()` | `payment_auth.request_authorization_code()` | `PaymentAuth.RequestAuthorizationCode()` | `paymentAuth.requestCode()` | `PaymentAuth.RequestCodeAsync()` |
| 14 | `POST /rest/v1/payment/authorization/validate` | `paymentAuth->validateCode()` | `paymentAuth.validateCode()` | `payment_auth.validate_authorization()` | `PaymentAuth.ValidateAuthorization()` | `paymentAuth.validateCode()` | `PaymentAuth.ValidateCodeAsync()` |
| 15 | `PUT /rest/v1/operation/order` | `orders->create()` | `orders.create()` | `orders.create()` | `Orders.Create()` | `orders.create()` | `Orders.CreateAsync()` |
| 16 | `GET /rest/v1/operation/order/{reference}` | `orders->get()` | `orders.get()` | `orders.get()` | `Orders.Get()` | `orders.get()` | `Orders.GetAsync()` |
| 17 | `POST /rest/v1/operation/budget` | `orders->budget()` | `orders.budget()` | `orders.calculate_budget()` | `Orders.CalculateBudget()` | `orders.quote()` / `budget()` | `Orders.QuoteAsync()` / `BudgetAsync()` |
| 18 | `GET /rest/v1/operation/p2p` | `orders->listP2p()` | `orders.listP2p()` | `orders.list_p2p()` | `Orders.ListP2P()` | `orders.listP2p()` | `Orders.ListP2pAsync()` |
| 19 | `GET /rest/v1/operation/delivery-zone/{iso2}` | `orders->deliveryZones()` | `orders.deliveryZones()` | `orders.list_delivery_zones()` | `Orders.ListDeliveryZones()` | `orders.getDeliveryZones()` | `Orders.GetDeliveryZonesAsync()` |
| 20 | `GET /rest/v1/wallet` | `wallet->get()` | `wallet.get()` | `wallet.get()` | `Wallet.Get()` | `wallet.getSummary()` | `Wallet.GetSummaryAsync()` |
| 21 | `GET /rest/v1/wallet/transactions/{pg}/{pgSize}` | `wallet->transactions()` | `wallet.transactions()` | `wallet.list_transactions()` | `Wallet.ListTransactions()` | `wallet.listTransactions()` | `Wallet.ListTransactionsAsync()` |
| 22 | `POST /rest/v1/wallet/transactions/export` | `wallet->exportTransactions()` | `wallet.exportTransactions()` | `wallet.export_transactions()` | `Wallet.ExportTransactions()` | `wallet.exportTransactions()` | `Wallet.ExportTransactionsAsync()` |
| 23 | `POST /rest/v1/wallet/transfer/{uid}` | `wallet->transfer()` | `wallet.transfer()` | `wallet.transfer()` | `Wallet.Transfer()` | `wallet.transfer()` | `Wallet.TransferAsync()` |
| 24 | `DELETE /rest/v1/wallet/transfer/{tid}/cancel` | `wallet->cancelTransfer()` | `wallet.cancelTransfer()` | `wallet.cancel_transfer()` | `Wallet.CancelTransfer()` | `wallet.cancelTransfer()` | `Wallet.CancelTransferAsync()` |

## Utilidades Compartidas

| Capacidad | PHP | TypeScript | Python | Go | Dart | C# |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Verificar Webhook** | `WebhookVerifier::verifySignature()` | `verifySignature()` | `WebhookVerifier.verify()` | `WebhookVerifier.Verify()` | `WebhookVerifier.verifySignature()` | `WebhookVerifier.VerifySignature()` |
| **Calculadora de Comisiones / Reparto** | `RemesitaClient::calculateMerchantAmount()` *(repartos)* | `calculateMerchantAmount()` *(repartos)* | `calculate_merchant_amount()` *(porcentaje + fijo)* | `CalculateMerchantAmount()` *(porcentaje + fijo)* | `calculateMerchantAmount()` *(neto, fijo, porcentaje, quienAsume)* | `RemesitaClient.CalculateMerchantAmount()` *(neto, fijo, porcentaje, quienAsume)* |
