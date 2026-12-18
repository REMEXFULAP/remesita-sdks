import type { HttpClient } from '../http.js';
import type {
  CreateOrderParams,
  DeliveryZonesOptions,
  ListP2pOptions,
  OrderBudgetParams,
} from '../types.js';

export class OrdersResource {
  private readonly http: HttpClient;

  constructor(http: HttpClient) {
    this.http = http;
  }

  create(params: CreateOrderParams): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'PUT',
      path: '/rest/v1/operation/order',
      body: params,
    });
  }

  get(reference: string): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: `/rest/v1/operation/order/${encodeURIComponent(reference)}`,
    });
  }

  budget(params: OrderBudgetParams): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'POST',
      path: '/rest/v1/operation/budget',
      body: params,
    });
  }

  listP2p(options: ListP2pOptions = {}): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: '/rest/v1/operation/p2p',
      query: {
        pg: options.pg,
        pgSize: options.pgSize,
        start: options.start,
        end: options.end,
      },
    });
  }

  deliveryZones(iso2: string, options: DeliveryZonesOptions = {}): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: `/rest/v1/operation/delivery-zone/${encodeURIComponent(iso2)}`,
      query: {
        currency: options.currency,
        sku: options.sku,
      },
      requiresAuth: false,
    });
  }
}
