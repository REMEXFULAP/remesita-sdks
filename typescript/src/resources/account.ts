import type { HttpClient } from '../http.js';
import type { UpdateProfileParams } from '../types.js';

export class AccountResource {
  private readonly http: HttpClient;

  constructor(http: HttpClient) {
    this.http = http;
  }

  me(): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: '/rest/v1/me',
    });
  }

  updateProfile(params: UpdateProfileParams): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'PATCH',
      path: '/rest/v1/me',
      body: params,
    });
  }

  listBusinesses(): Promise<Array<Record<string, unknown>>> {
    return this.http.request({
      method: 'GET',
      path: '/rest/v1/business',
    });
  }

  lookupCode(code: string): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: `/rest/v1/user/lookup-code/${encodeURIComponent(code)}`,
    });
  }

  balance(): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: '/rest/v1/balance',
    });
  }

  limits(locale?: string): Promise<Record<string, unknown>> {
    return this.http.request({
      method: 'GET',
      path: '/rest/v1/limits',
      query: locale !== undefined ? { locale } : undefined,
    });
  }
}
