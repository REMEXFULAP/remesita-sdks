import type { HttpClient } from '../http.js';
import type { AuthResponse } from '../types.js';

export class AuthResource {
  private readonly http: HttpClient;

  constructor(http: HttpClient) {
    this.http = http;
  }

  authenticate(apiKey?: string, apiSecret?: string): Promise<AuthResponse> {
    return this.http.authenticate(apiKey, apiSecret);
  }
}
