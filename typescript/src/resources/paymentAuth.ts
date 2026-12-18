import type { HttpClient } from '../http.js';
import type {
  PaymentAuthorizationInitParams,
  PaymentAuthorizationRequestParams,
  PaymentAuthorizationValidateParams,
  PaymentInitiateParams,
} from '../types.js';

export class PaymentAuthResource {
  private readonly http: HttpClient;

  constructor(http: HttpClient) {
    this.http = http;
  }

  async initiate(params: PaymentInitiateParams): Promise<Record<string, unknown>> {
    const payload: Record<string, unknown> = { ...params };
    if (payload.feeAssumedBy === undefined && payload.feeAassumedBy !== undefined) {
      payload.feeAssumedBy = payload.feeAassumedBy;
    }
    delete payload.feeAassumedBy;

    const response = await this.http.request<Record<string, unknown>>({
      method: 'POST',
      path: '/rest/v1/payment/initiate',
      body: payload,
    });

    if (response && (response.feeAssumedBy !== undefined || response.feeAassumedBy !== undefined)) {
      response.feeAssumedBy = response.feeAssumedBy ?? response.feeAassumedBy;
    }

    return response;
  }

  async initAuthorization(params: PaymentAuthorizationInitParams): Promise<Record<string, unknown>> {
    const payload: Record<string, unknown> = { ...params };
    if (payload.feeAssumedBy === undefined && payload.feeAassumedBy !== undefined) {
      payload.feeAssumedBy = payload.feeAassumedBy;
    }
    delete payload.feeAassumedBy;

    const response = await this.http.request<Record<string, unknown>>({
      method: 'POST',
      path: '/rest/v1/payment/authorization/init',
      body: payload,
    });

    if (response && (response.feeAssumedBy !== undefined || response.feeAassumedBy !== undefined)) {
      response.feeAssumedBy = response.feeAssumedBy ?? response.feeAassumedBy;
    }

    return response;
  }

  requestCode(params: PaymentAuthorizationRequestParams): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'POST',
      path: '/rest/v1/payment/authorization/request',
      body: params,
    });
  }

  validateCode(params: PaymentAuthorizationValidateParams): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'POST',
      path: '/rest/v1/payment/authorization/validate',
      body: params,
    });
  }
}
