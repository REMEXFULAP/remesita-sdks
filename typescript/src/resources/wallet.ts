import type { HttpClient } from '../http.js';
import type {
  WalletExportParams,
  WalletTransactionsFilters,
  WalletTransferParams,
  WalletTransferTotpHeaders,
} from '../types.js';

export class WalletResource {
  private readonly http: HttpClient;

  constructor(http: HttpClient) {
    this.http = http;
  }

  get(): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: '/rest/v1/wallet',
    });
  }

  transactions(
    pg = 1,
    pgSize = 25,
    filters: WalletTransactionsFilters = {}
  ): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: `/rest/v1/wallet/transactions/${pg}/${pgSize}`,
      query: {
        walletId: filters.walletId,
        balanceType: filters.balanceType,
        currency: filters.currency,
        q: filters.q,
        from: filters.from,
        to: filters.to,
      },
    });
  }

  exportTransactions(params: WalletExportParams = {}): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'POST',
      path: '/rest/v1/wallet/transactions/export',
      body: params,
    });
  }

  transfer(
    uid: string,
    params: WalletTransferParams,
    totpHeaders: WalletTransferTotpHeaders = {}
  ): Promise<Record<string, unknown>> {
    const headers = this.normalizeTotpHeaders(totpHeaders);
    return this.http.request({
      method: 'POST',
      path: `/rest/v1/wallet/transfer/${encodeURIComponent(uid)}`,
      body: params,
      headers,
    });
  }

  cancelTransfer(tid: string): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'DELETE',
      path: `/rest/v1/wallet/transfer/${encodeURIComponent(tid)}/cancel`,
    });
  }

  private normalizeTotpHeaders(totpHeaders: WalletTransferTotpHeaders): Record<string, string> {
    const aliasMap: Record<string, string> = {
      'x-totp-code': 'x-totp-code',
      totpcode: 'x-totp-code',
      'x-totp-seed': 'x-totp-seed',
      totpseed: 'x-totp-seed',
      'x-transfer-autorization-code': 'x-transfer-autorization-code',
      'x-transfer-authorization-code': 'x-transfer-autorization-code',
      transferautorizationcode: 'x-transfer-autorization-code',
      transferauthorizationcode: 'x-transfer-autorization-code',
    };

    const normalized: Record<string, string> = {};
    for (const [key, value] of Object.entries(totpHeaders)) {
      if (value === undefined || value === '') {
        continue;
      }
      const lower = key.toLowerCase();
      const target = aliasMap[lower] ?? lower;
      normalized[target] = value;
    }

    return normalized;
  }
}
