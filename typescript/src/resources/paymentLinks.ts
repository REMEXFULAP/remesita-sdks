import type { HttpClient } from '../http.js';
import type { CreatePaymentLinkParams, ListPaymentLinksOptions } from '../types.js';

export class PaymentLinksResource {
  private readonly http: HttpClient;

  constructor(http: HttpClient) {
    this.http = http;
  }

  create(params: CreatePaymentLinkParams): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'POST',
      path: '/rest/v1/payment-link',
      body: params,
    });
  }

  list(businessUnitIdOrWallet: string, options: ListPaymentLinksOptions = {}): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: `/rest/v1/payment/${encodeURIComponent(businessUnitIdOrWallet)}/links`,
      query: {
        pg: options.pg ?? 1,
        pgSize: options.pgSize ?? 25,
      },
    });
  }

  delete(businessUnitId: string, id: string): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'DELETE',
      path: `/rest/v1/payment/${encodeURIComponent(businessUnitId)}/link/${encodeURIComponent(id)}`,
    });
  }
}
