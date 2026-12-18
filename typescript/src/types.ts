export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export interface HttpRequest {
  method: HttpMethod;
  url: string;
  headers: Record<string, string>;
  body?: string;
  timeoutMs: number;
}

export interface HttpResponse {
  status: number;
  headers: Record<string, string>;
  body: string;
}

export type HttpTransport = (request: HttpRequest) => Promise<HttpResponse>;

export type Sleeper = (ms: number) => Promise<void>;

export interface RemesitaClientOptions {
  baseUrl?: string;
  apiKey?: string;
  apiSecret?: string;
  accessToken?: string;
  timeoutMs?: number;
  maxRetries?: number;
  headers?: Record<string, string>;
  fetch?: typeof globalThis.fetch;
  transport?: HttpTransport;
  sleeper?: Sleeper;
}

export interface DistributionItem {
  account: string;
  fixed_amount?: number;
  percentage_amount?: number;
  percentage?: number;
}

export interface SubscriptionConfig {
  id?: number;
  amount: number;
  frequency: 'daily' | 'weekly' | 'monthly' | 'yearly';
  times?: number;
  start: string;
  end: string;
}

export interface AuthResponse {
  accessToken?: string;
  user?: Record<string, unknown>;
  [key: string]: unknown;
}

export interface UpdateProfileParams {
  name?: string;
  gender?: 'M' | 'F' | 'O';
  countryIso?: string;
  phone?: string;
}

export interface CreatePaymentLinkParams {
  businessUnitId?: string;
  amount?: number;
  concept: string;
  ipnUrl?: string;
  successUrl?: string;
  cancelUrl?: string;
  customId?: string;
  payerName?: string;
  payerPhone?: string;
  payerEmail?: string;
  collectionAccount?: string;
  feeAssumedBy?: 'payer' | 'collector';
  methods?: string[];
  allowTips?: boolean;
}

export interface ListPaymentLinksOptions {
  pg?: number;
  pgSize?: number;
}

export interface PaymentInitiateParams {
  businessUnitId: string;
  amount?: number;
  concept: string;
  account: string;
  feeAssumedBy?: 'payer' | 'collector';
  feeAassumedBy?: 'payer' | 'collector';
  paymentAuthorizationToken?: string;
  customId?: string;
  ipnUrl?: string;
  intent?: 'capture' | 'quotation' | 'auth';
  distribution?: DistributionItem[];
  subscription?: SubscriptionConfig;
}

export interface PaymentAuthorizationInitParams {
  businessUnitId: string;
  account: string;
  feeAssumedBy?: 'payer' | 'collector';
  feeAassumedBy?: 'payer' | 'collector';
  distribution?: DistributionItem[];
  subscription?: SubscriptionConfig;
}

export interface PaymentAuthorizationRequestParams {
  paymentSession: string;
  channel: string;
}

export interface PaymentAuthorizationValidateParams {
  paymentSession: string;
  paymentAuthorizationToken: string;
  code: string;
  recipientAccount?: string;
}

export interface CreateOrderParams {
  businessUnitId: string;
  sku: string;
  recipientAmount: number;
  recipientAccount: string;
  recipientName: string;
  recipientPhone: string;
  recipientIdNumber?: string;
  recipientEmail?: string;
  recipientIso?: string;
  recipientRelationship?: string;
  reference?: string;
  paymentMethod?: 'WALLET' | 'PREPAID_CARD_BALANCE';
  senderName?: string;
  senderPhone?: string;
  senderEmail?: string;
  speed?: string;
  packageId?: string;
}

export interface OrderBudgetParams {
  businessUnitId?: string;
  sku: string;
  recipientAmount: number;
  paymentMethod?: string;
  recipientIso?: string;
}

export interface ListP2pOptions {
  pg?: number;
  pgSize?: number;
  start?: string;
  end?: string;
}

export interface DeliveryZonesOptions {
  currency?: string;
  sku?: string;
}

export interface WalletTransactionsFilters {
  walletId?: number;
  balanceType?: string;
  currency?: string;
  q?: string;
  from?: string;
  to?: string;
}

export interface WalletExportParams {
  format?: 'pdf' | 'json' | 'csv';
  email?: string;
  balanceType?: string;
  currency?: string;
  q?: string;
}

export interface WalletTransferParams {
  amount: number;
  memo?: string;
  bid?: string;
  speed?: 'express' | 'regular';
  ref?: string;
  sess?: string;
  totpCode?: string;
}

export interface WalletTransferTotpHeaders {
  'x-totp-code'?: string;
  'x-totp-seed'?: string;
  'x-transfer-autorization-code'?: string;
  totpCode?: string;
  totpSeed?: string;
  transferAuthorizationCode?: string;
  transferAutorizationCode?: string;
  [key: string]: string | undefined;
}
