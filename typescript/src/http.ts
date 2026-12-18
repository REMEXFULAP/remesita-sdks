import {
  AuthenticationError,
  KycRequiredError,
  NotFoundError,
  PermissionError,
  RateLimitError,
  RemesitaError,
  TotpRequiredError,
  ValidationError,
} from './errors.js';
import type {
  AuthResponse,
  HttpMethod,
  HttpResponse,
  HttpTransport,
  RemesitaClientOptions,
  Sleeper,
} from './types.js';

export const DEFAULT_BASE_URL = 'https://api.remesita.com';
export const DEFAULT_TIMEOUT_MS = 30_000;
export const DEFAULT_MAX_RETRIES = 2;
export const SDK_USER_AGENT = 'remesita-sdk-typescript/1.1.0';

export function normalizeAccessToken(token?: string | null): string | null {
  if (token == null) {
    return null;
  }
  const stripped = token.trim().replace(/^Bearer\s+/i, '').trim();
  return stripped.length > 0 ? stripped : null;
}

export function createFetchTransport(fetchImpl?: typeof globalThis.fetch): HttpTransport {
  const fetcher = fetchImpl ?? globalThis.fetch;
  if (typeof fetcher !== 'function') {
    throw new RemesitaError('No fetch implementation available. Provide options.fetch or options.transport on Node < 18.');
  }

  return async (request): Promise<HttpResponse> => {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), request.timeoutMs);

    try {
      const response = await fetcher(request.url, {
        method: request.method,
        headers: request.headers,
        body: request.body,
        signal: controller.signal,
      });

      const headers: Record<string, string> = {};
      response.headers.forEach((value, key) => {
        headers[key.toLowerCase()] = value;
      });

      const body = await response.text();
      return {
        status: response.status,
        headers,
        body,
      };
    } catch (error) {
      if (error instanceof RemesitaError) {
        throw error;
      }
      const msg = error instanceof Error ? error.message : String(error);
      throw new RemesitaError(`HTTP transport error: ${msg}`);
    } finally {
      clearTimeout(timer);
    }
  };
}

export const defaultSleeper: Sleeper = (ms: number): Promise<void> => {
  if (ms <= 0) {
    return Promise.resolve();
  }
  return new Promise((resolve) => setTimeout(resolve, ms));
};

export interface RequestOptions {
  method: HttpMethod;
  path: string;
  query?: Record<string, string | number | boolean | undefined | null>;
  body?: unknown;
  headers?: Record<string, string>;
  requiresAuth?: boolean;
}

export class HttpClient {
  readonly baseUrl: string;
  readonly timeoutMs: number;
  readonly maxRetries: number;

  private readonly apiKey: string | null;
  private readonly apiSecret: string | null;
  private accessToken: string | null;
  private readonly defaultHeaders: Record<string, string>;
  private readonly transport: HttpTransport;
  private readonly sleeper: Sleeper;

  constructor(options: RemesitaClientOptions = {}) {
    const rawBase = (options.baseUrl ?? DEFAULT_BASE_URL).replace(/\/+$/, '');
    this.baseUrl = rawBase.length > 0 ? rawBase : DEFAULT_BASE_URL;
    this.apiKey = options.apiKey && options.apiKey.length > 0 ? options.apiKey : null;
    this.apiSecret = options.apiSecret && options.apiSecret.length > 0 ? options.apiSecret : null;
    this.accessToken = normalizeAccessToken(options.accessToken);
    this.timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS;
    this.maxRetries = Math.max(0, options.maxRetries ?? DEFAULT_MAX_RETRIES);
    this.defaultHeaders = { ...(options.headers ?? {}) };
    this.transport = options.transport ?? createFetchTransport(options.fetch);
    this.sleeper = options.sleeper ?? defaultSleeper;
  }

  getAccessToken(): string | null {
    return this.accessToken;
  }

  setAccessToken(token?: string | null): void {
    this.accessToken = normalizeAccessToken(token);
  }

  async authenticate(apiKey?: string, apiSecret?: string): Promise<AuthResponse> {
    const key = apiKey && apiKey.length > 0 ? apiKey : this.apiKey;
    const secret = apiSecret && apiSecret.length > 0 ? apiSecret : this.apiSecret;

    if (!key || !secret) {
      throw new AuthenticationError('API key and API secret are required for authentication.', { statusCode: 401 });
    }

    const data = await this.request<AuthResponse>({
      method: 'POST',
      path: '/rest/v1/auth',
      body: { api_key: key, api_secret: secret },
      requiresAuth: false,
    });

    if (typeof data.accessToken === 'string') {
      const normalized = normalizeAccessToken(data.accessToken);
      this.accessToken = normalized;
      if (normalized !== null) {
        data.accessToken = normalized;
      }
    }

    return data;
  }

  async request<T = Record<string, unknown>>(options: RequestOptions): Promise<T> {
    const requiresAuth = options.requiresAuth ?? true;

    if (requiresAuth && this.accessToken === null && this.apiKey !== null && this.apiSecret !== null) {
      await this.authenticate();
    }

    const url = this.buildUrl(options.path, options.query);
    const encodedBody = options.body !== undefined ? JSON.stringify(options.body) : undefined;

    let hasRetriedAuth = false;
    let rateLimitAttempt = 0;

    while (true) {
      const headers = this.buildHeaders(encodedBody !== undefined, options.headers);
      const response = await this.transport({
        method: options.method,
        url,
        headers,
        body: encodedBody,
        timeoutMs: this.timeoutMs,
      });

      const status = response.status;

      if (
        status === 401 &&
        requiresAuth &&
        !hasRetriedAuth &&
        this.apiKey !== null &&
        this.apiSecret !== null
      ) {
        hasRetriedAuth = true;
        this.accessToken = null;
        await this.authenticate();
        continue;
      }

      if (status === 429 && rateLimitAttempt < this.maxRetries) {
        const delaySec = this.parseRetryAfter(this.getHeader(response.headers, 'retry-after'), rateLimitAttempt);
        rateLimitAttempt += 1;
        await this.sleeper(Math.round(delaySec * 1000));
        continue;
      }

      const decoded = this.tryParseJson(response.body);

      if (status >= 200 && status < 300) {
        if (this.isRecord(decoded) && decoded.success === false) {
          throw this.buildError(status, decoded, response);
        }
        return (decoded !== undefined ? decoded : {}) as T;
      }

      throw this.buildError(status, decoded, response);
    }
  }

  private buildUrl(
    path: string,
    query?: Record<string, string | number | boolean | undefined | null>
  ): string {
    const cleanPath = path.replace(/^\/+/, '');
    let url = `${this.baseUrl}/${cleanPath}`;
    if (!query) {
      return url;
    }

    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(query)) {
      if (value !== undefined && value !== null) {
        params.append(key, String(value));
      }
    }

    const qs = params.toString();
    if (qs.length > 0) {
      url += `?${qs}`;
    }
    return url;
  }

  private buildHeaders(hasJsonBody: boolean, extraHeaders?: Record<string, string>): Record<string, string> {
    const headers: Record<string, string> = {
      ...this.defaultHeaders,
      Accept: 'application/json',
      'User-Agent': SDK_USER_AGENT,
    };

    if (hasJsonBody) {
      headers['Content-Type'] = 'application/json';
    }

    if (this.accessToken !== null) {
      headers.Authorization = `Bearer ${this.accessToken}`;
    }

    if (extraHeaders) {
      for (const [key, value] of Object.entries(extraHeaders)) {
        headers[key] = value;
      }
    }

    return headers;
  }

  private getHeader(headers: Record<string, string>, name: string): string | null {
    const target = name.toLowerCase();
    for (const [key, value] of Object.entries(headers)) {
      if (key.toLowerCase() === target) {
        return value;
      }
    }
    return null;
  }

  private parseRetryAfter(headerValue: string | null, attempt: number): number {
    if (headerValue !== null) {
      const trimmed = headerValue.trim();
      if (trimmed.length > 0) {
        const numeric = Number(trimmed);
        if (!Number.isNaN(numeric) && Number.isFinite(numeric)) {
          return Math.max(0, numeric);
        }
        const parsedDate = Date.parse(trimmed);
        if (!Number.isNaN(parsedDate)) {
          return Math.max(0, (parsedDate - Date.now()) / 1000);
        }
      }
    }
    return Math.min(30, 0.5 * 2 ** attempt);
  }

  private tryParseJson(rawBody: string): unknown {
    const trimmed = rawBody.trim();
    if (trimmed.length === 0) {
      return undefined;
    }
    try {
      return JSON.parse(trimmed);
    } catch {
      return undefined;
    }
  }

  private isRecord(value: unknown): value is Record<string, unknown> {
    return typeof value === 'object' && value !== null && !Array.isArray(value);
  }

  private buildError(status: number, decoded: unknown, response: HttpResponse): RemesitaError {
    const record = this.isRecord(decoded) ? decoded : null;
    const apiCode = record && typeof record.code === 'string' ? record.code : null;
    const errorCode =
      record && (typeof record.errorCode === 'number' || typeof record.errorCode === 'string')
        ? record.errorCode
        : null;

    let message = `Remesita API error (HTTP ${status})`;
    if (record) {
      if (typeof record.error === 'string' && record.error.length > 0) {
        message = record.error;
      } else if (typeof record.message === 'string' && record.message.length > 0) {
        message = record.message;
      }
    }

    const baseOpts = {
      statusCode: status,
      code: apiCode,
      errorCode,
      details: decoded ?? null,
      rawBody: response.body,
      headers: response.headers,
    };

    if (apiCode === 'KYC_REQUIRED') {
      return new KycRequiredError(message, baseOpts);
    }

    switch (status) {
      case 400:
      case 422:
        return new ValidationError(message, baseOpts);
      case 401:
        return new AuthenticationError(message, baseOpts);
      case 403:
        return new PermissionError(message, baseOpts);
      case 404:
        return new NotFoundError(message, baseOpts);
      case 429: {
        const retryHeader = this.getHeader(response.headers, 'retry-after');
        const parsed = retryHeader !== null && retryHeader.trim().length > 0 ? Number(retryHeader.trim()) : NaN;
        const retryAfter = !Number.isNaN(parsed) && Number.isFinite(parsed) ? Math.max(0, parsed) : null;
        return new RateLimitError(message, { ...baseOpts, retryAfter });
      }
      case 511:
        return new TotpRequiredError(message, baseOpts);
      default:
        return new RemesitaError(message, baseOpts);
    }
  }
}
