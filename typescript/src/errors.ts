export interface RemesitaErrorOptions {
  statusCode?: number;
  code?: string | null;
  errorCode?: number | string | null;
  details?: unknown;
  rawBody?: string | null;
  headers?: Record<string, string>;
}

export class RemesitaError extends Error {
  readonly statusCode: number;
  readonly code: string | null;
  readonly errorCode: number | string | null;
  readonly details: unknown;
  readonly rawBody: string | null;
  readonly headers: Record<string, string>;

  constructor(message: string, options: RemesitaErrorOptions = {}) {
    super(message);
    this.name = new.target.name;
    this.statusCode = options.statusCode ?? 0;
    this.code = options.code ?? null;
    this.errorCode = options.errorCode ?? null;
    this.details = options.details ?? null;
    this.rawBody = options.rawBody ?? null;
    this.headers = options.headers ?? {};
  }
}

export class ValidationError extends RemesitaError {}

export class AuthenticationError extends RemesitaError {}

export class PermissionError extends RemesitaError {}

export class KycRequiredError extends PermissionError {}

export class NotFoundError extends RemesitaError {}

export class RateLimitError extends RemesitaError {
  readonly retryAfter: number | null;

  constructor(message: string, options: RemesitaErrorOptions & { retryAfter?: number | null } = {}) {
    super(message, options);
    this.retryAfter = options.retryAfter ?? null;
  }
}

export class TotpRequiredError extends RemesitaError {}
