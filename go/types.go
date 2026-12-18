package remesita

// AuthResponse represents the payload returned by POST /rest/v1/auth.
type AuthResponse struct {
	AccessToken string         `json:"accessToken"`
	TokenType   string         `json:"tokenType,omitempty"`
	ExpiresIn   int            `json:"expiresIn,omitempty"`
	User        map[string]any `json:"user,omitempty"`
}

// UpdateProfileRequest represents the body for PATCH /rest/v1/me.
type UpdateProfileRequest struct {
	Name       string `json:"name,omitempty"`
	Gender     string `json:"gender,omitempty"`
	CountryISO string `json:"countryIso,omitempty"`
	Phone      string `json:"phone,omitempty"`
}

// DistributionItem defines a payment split target.
type DistributionItem struct {
	Account          string   `json:"account"`
	FixedAmount      *float64 `json:"fixed_amount,omitempty"`
	PercentageAmount *float64 `json:"percentage_amount,omitempty"`
}

// SubscriptionConfig defines recurring payment parameters.
type SubscriptionConfig struct {
	ID        int     `json:"id,omitempty"`
	Amount    float64 `json:"amount"`
	Frequency string  `json:"frequency"`
	Times     int     `json:"times,omitempty"`
	Start     string  `json:"start"`
	End       string  `json:"end"`
}

// CreatePaymentLinkRequest represents the body for POST /rest/v1/payment-link.
type CreatePaymentLinkRequest struct {
	BusinessUnitID    string   `json:"businessUnitId,omitempty"`
	Amount            *float64 `json:"amount,omitempty"`
	Concept           string   `json:"concept"`
	IpnURL            string   `json:"ipnUrl,omitempty"`
	SuccessURL        string   `json:"successUrl,omitempty"`
	CancelURL         string   `json:"cancelUrl,omitempty"`
	CustomID          string   `json:"customId,omitempty"`
	PayerName         string   `json:"payerName,omitempty"`
	PayerPhone        string   `json:"payerPhone,omitempty"`
	PayerEmail        string   `json:"payerEmail,omitempty"`
	CollectionAccount string   `json:"collectionAccount,omitempty"`
	FeeAssumedBy      string   `json:"feeAssumedBy,omitempty"`
	Methods           []string `json:"methods,omitempty"`
	AllowTips         *bool    `json:"allowTips,omitempty"`
}

// PaymentLinkResponse represents the payload returned by POST /rest/v1/payment-link.
type PaymentLinkResponse struct {
	Link      string `json:"link"`
	CutID     string `json:"cutid,omitempty"`
	Address   string `json:"address,omitempty"`
	Reference string `json:"reference,omitempty"`
	ExpireAt  string `json:"expire_at,omitempty"`
}

// ListPaymentLinksOptions represents optional query parameters for listing payment links.
type ListPaymentLinksOptions struct {
	Page     int
	PageSize int
}

// InitiatePaymentRequest represents the body for POST /rest/v1/payment/initiate.
type InitiatePaymentRequest struct {
	BusinessUnitID            string              `json:"businessUnitId"`
	Amount                    *float64            `json:"amount,omitempty"`
	Concept                   string              `json:"concept"`
	Account                   string              `json:"account"`
	FeeAssumedBy              string              `json:"feeAssumedBy,omitempty"`
	FeeAassumedBy             string              `json:"-"`
	PaymentAuthorizationToken string              `json:"paymentAuthorizationToken,omitempty"`
	CustomID                  string              `json:"customId,omitempty"`
	IpnURL                    string              `json:"ipnUrl,omitempty"`
	Intent                    string              `json:"intent,omitempty"`
	Distribution              []DistributionItem  `json:"distribution,omitempty"`
	Subscription              *SubscriptionConfig `json:"subscription,omitempty"`
}

// InitiatePaymentResponse represents the normalized response from POST /rest/v1/payment/initiate.
type InitiatePaymentResponse struct {
	Status                    string           `json:"status,omitempty"`
	Order                     string           `json:"order,omitempty"`
	PaymentAuthorizationToken string           `json:"paymentAuthorizationToken,omitempty"`
	FeeAssumedBy              string           `json:"feeAssumedBy,omitempty"`
	FeeAassumedBy             string           `json:"feeAassumedBy,omitempty"`
	Fee                       float64          `json:"fee,omitempty"`
	TotalAmount               float64          `json:"totalAmount,omitempty"`
	Breakdown                 []map[string]any `json:"breakdown,omitempty"`
	Account                   string           `json:"account,omitempty"`
	Issuer                    string           `json:"issuer,omitempty"`
	Expire                    string           `json:"expire,omitempty"`
	CardHolder                string           `json:"cardHolder,omitempty"`
	Options                   []any            `json:"options,omitempty"`
	PaymentSession            string           `json:"paymentSession,omitempty"`
	Error                     string           `json:"error,omitempty"`
}

// InitAuthorizationRequest represents the body for POST /rest/v1/payment/authorization/init.
type InitAuthorizationRequest struct {
	BusinessUnitID string              `json:"businessUnitId"`
	Account        string              `json:"account"`
	FeeAssumedBy   string              `json:"feeAssumedBy,omitempty"`
	Distribution   []DistributionItem  `json:"distribution,omitempty"`
	Subscription   *SubscriptionConfig `json:"subscription,omitempty"`
}

// AuthorizationInitResponse represents the 203/200 response from POST /rest/v1/payment/authorization/init.
type AuthorizationInitResponse struct {
	Status         string `json:"status,omitempty"`
	Options        []any  `json:"options,omitempty"`
	PaymentSession string `json:"paymentSession,omitempty"`
}

// RequestAuthorizationCodeRequest represents the body for POST /rest/v1/payment/authorization/request.
type RequestAuthorizationCodeRequest struct {
	PaymentSession string `json:"paymentSession"`
	Channel        string `json:"channel"`
}

// AuthorizationRequestResponse represents the response from POST /rest/v1/payment/authorization/request.
type AuthorizationRequestResponse struct {
	Status                    string `json:"status,omitempty"`
	PaymentSession            string `json:"paymentSession,omitempty"`
	PaymentAuthorizationToken string `json:"paymentAuthorizationToken,omitempty"`
}

// ValidateAuthorizationRequest represents the body for POST /rest/v1/payment/authorization/validate.
type ValidateAuthorizationRequest struct {
	PaymentSession            string `json:"paymentSession"`
	PaymentAuthorizationToken string `json:"paymentAuthorizationToken"`
	Code                      string `json:"code"`
	RecipientAccount          string `json:"recipientAccount,omitempty"`
}

// CreateOrderRequest represents the body for PUT /rest/v1/operation/order.
type CreateOrderRequest struct {
	BusinessUnitID        string  `json:"businessUnitId"`
	SKU                   string  `json:"sku"`
	RecipientAmount       float64 `json:"recipientAmount"`
	RecipientAccount      string  `json:"recipientAccount"`
	RecipientName         string  `json:"recipientName"`
	RecipientPhone        string  `json:"recipientPhone"`
	RecipientIDNumber     string  `json:"recipientIdNumber,omitempty"`
	RecipientEmail        string  `json:"recipientEmail,omitempty"`
	RecipientISO          string  `json:"recipientIso,omitempty"`
	RecipientRelationship string  `json:"recipientRelationship,omitempty"`
	Reference             string  `json:"reference,omitempty"`
	PaymentMethod         string  `json:"paymentMethod,omitempty"`
	SenderName            string  `json:"senderName,omitempty"`
	SenderPhone           string  `json:"senderPhone,omitempty"`
	SenderEmail           string  `json:"senderEmail,omitempty"`
	Speed                 string  `json:"speed,omitempty"`
	PackageID             string  `json:"packageId,omitempty"`
}

// CalculateBudgetRequest represents the body for POST /rest/v1/operation/budget.
type CalculateBudgetRequest struct {
	BusinessUnitID  string  `json:"businessUnitId,omitempty"`
	SKU             string  `json:"sku"`
	RecipientAmount float64 `json:"recipientAmount"`
	PaymentMethod   string  `json:"paymentMethod,omitempty"`
	RecipientISO    string  `json:"recipientIso,omitempty"`
}

// ListP2POptions represents query options for GET /rest/v1/operation/p2p.
type ListP2POptions struct {
	Page     int
	PageSize int
	Start    string
	End      string
}

// ListDeliveryZonesOptions represents query options for GET /rest/v1/operation/delivery-zone/{iso2}.
type ListDeliveryZonesOptions struct {
	Currency string
	SKU      string
}

// ListWalletTransactionsOptions represents query options for GET /rest/v1/wallet/transactions/{pg}/{pgSize}.
type ListWalletTransactionsOptions struct {
	WalletID    *int
	BalanceType string
	Currency    string
	Query       string
	From        string
	To          string
}

// ExportTransactionsRequest represents the body for POST /rest/v1/wallet/transactions/export.
type ExportTransactionsRequest struct {
	Format      string `json:"format,omitempty"`
	Email       string `json:"email,omitempty"`
	BalanceType string `json:"balanceType,omitempty"`
	Currency    string `json:"currency,omitempty"`
	Query       string `json:"q,omitempty"`
}

// WalletTransferRequest represents the body and optional TOTP headers for POST /rest/v1/wallet/transfer/{uid}.
type WalletTransferRequest struct {
	Amount                    float64 `json:"amount"`
	Memo                      string  `json:"memo,omitempty"`
	BusinessUnitID            string  `json:"bid,omitempty"`
	Speed                     string  `json:"speed,omitempty"`
	Reference                 string  `json:"ref,omitempty"`
	Session                   string  `json:"sess,omitempty"`
	TotpCode                  string  `json:"totpCode,omitempty"`
	TotpSeed                  string  `json:"-"`
	TransferAuthorizationCode string  `json:"-"`
}
