import { HttpClient } from './http.js';
import { AccountResource } from './resources/account.js';
import { AuthResource } from './resources/auth.js';
import { OrdersResource } from './resources/orders.js';
import { PaymentAuthResource } from './resources/paymentAuth.js';
import { PaymentLinksResource } from './resources/paymentLinks.js';
import { WalletResource } from './resources/wallet.js';
import type { DistributionItem, RemesitaClientOptions } from './types.js';

export function calculateMerchantAmount(
  totalAmount: number,
  distribution: DistributionItem[] = []
): number {
  let allocated = 0;
  for (const item of distribution) {
    if (typeof item.fixed_amount === 'number' && Number.isFinite(item.fixed_amount)) {
      allocated += item.fixed_amount;
    }
    const percentage = item.percentage_amount ?? item.percentage;
    if (typeof percentage === 'number' && Number.isFinite(percentage)) {
      allocated += totalAmount * (percentage / 100);
    }
  }

  const remaining = Math.round(Math.max(0, totalAmount - allocated) * 100) / 100;
  return remaining === 0 ? 0 : remaining;
}

export class RemesitaClient {
  readonly auth: AuthResource;
  readonly account: AccountResource;
  readonly paymentLinks: PaymentLinksResource;
  readonly paymentAuth: PaymentAuthResource;
  readonly orders: OrdersResource;
  readonly wallet: WalletResource;

  private readonly http: HttpClient;

  constructor(options: RemesitaClientOptions = {}) {
    this.http = new HttpClient(options);

    this.auth = new AuthResource(this.http);
    this.account = new AccountResource(this.http);
    this.paymentLinks = new PaymentLinksResource(this.http);
    this.paymentAuth = new PaymentAuthResource(this.http);
    this.orders = new OrdersResource(this.http);
    this.wallet = new WalletResource(this.http);
  }

  get baseUrl(): string {
    return this.http.baseUrl;
  }

  get timeoutMs(): number {
    return this.http.timeoutMs;
  }

  getAccessToken(): string | null {
    return this.http.getAccessToken();
  }

  setAccessToken(token?: string | null): void {
    this.http.setAccessToken(token);
  }

  calculateMerchantAmount(totalAmount: number, distribution: DistributionItem[] = []): number {
    return calculateMerchantAmount(totalAmount, distribution);
  }

  static calculateMerchantAmount(totalAmount: number, distribution: DistributionItem[] = []): number {
    return calculateMerchantAmount(totalAmount, distribution);
  }
}
