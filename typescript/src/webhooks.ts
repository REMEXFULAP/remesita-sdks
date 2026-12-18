import { createHmac, timingSafeEqual } from 'node:crypto';

export const DEFAULT_WEBHOOK_TOLERANCE_SECONDS = 300;

function constantTimeEqualHex(expectedHex: string, candidateHex: string): boolean {
  const normalized = candidateHex.toLowerCase();
  if (!/^[0-9a-f]+$/.test(normalized)) {
    return false;
  }
  const a = Buffer.from(expectedHex, 'utf8');
  const b = Buffer.from(normalized, 'utf8');
  if (a.length !== b.length) {
    return false;
  }
  return timingSafeEqual(a, b);
}

export function signPayload(
  rawBody: string | Buffer,
  secret: string,
  timestamp?: number | null
): string {
  const bodyStr = typeof rawBody === 'string' ? rawBody : rawBody.toString('utf8');
  if (timestamp !== undefined && timestamp !== null) {
    const sig = createHmac('sha256', secret).update(`${timestamp}.${bodyStr}`, 'utf8').digest('hex');
    return `t=${timestamp},v1=${sig}`;
  }
  return createHmac('sha256', secret).update(bodyStr, 'utf8').digest('hex');
}

export function verifySignature(
  rawBody: string | Buffer,
  signatureHeader: string,
  secret: string,
  toleranceSeconds = DEFAULT_WEBHOOK_TOLERANCE_SECONDS,
  nowTimestamp: number | null = null
): boolean {
  const header = signatureHeader.trim();
  if (header.length === 0 || secret.length === 0) {
    return false;
  }

  const bodyStr = typeof rawBody === 'string' ? rawBody : rawBody.toString('utf8');

  if (header.includes('t=') || header.includes('v1=')) {
    let timestampStr: string | null = null;
    const signatures: string[] = [];

    for (const part of header.split(',')) {
      const idx = part.indexOf('=');
      if (idx === -1) {
        continue;
      }
      const key = part.slice(0, idx).trim();
      const val = part.slice(idx + 1).trim();
      if (key === 't' && /^\d+$/.test(val)) {
        timestampStr = val;
      } else if (key === 'v1' && val.length > 0) {
        signatures.push(val);
      }
    }

    if (timestampStr === null || signatures.length === 0) {
      return false;
    }

    const timestamp = Number(timestampStr);
    if (toleranceSeconds > 0) {
      const now = nowTimestamp !== null ? nowTimestamp : Math.floor(Date.now() / 1000);
      if (Math.abs(now - timestamp) > toleranceSeconds) {
        return false;
      }
    }

    const expected = createHmac('sha256', secret).update(`${timestamp}.${bodyStr}`, 'utf8').digest('hex');
    return signatures.some((sig) => constantTimeEqualHex(expected, sig));
  }

  const candidate = header.replace(/^sha256=/i, '');
  const expected = createHmac('sha256', secret).update(bodyStr, 'utf8').digest('hex');
  return constantTimeEqualHex(expected, candidate);
}

export class WebhookVerifier {
  static verifySignature(
    rawBody: string | Buffer,
    signatureHeader: string,
    secret: string,
    toleranceSeconds = DEFAULT_WEBHOOK_TOLERANCE_SECONDS,
    nowTimestamp: number | null = null
  ): boolean {
    return verifySignature(rawBody, signatureHeader, secret, toleranceSeconds, nowTimestamp);
  }

  static signPayload(
    rawBody: string | Buffer,
    secret: string,
    timestamp?: number | null
  ): string {
    return signPayload(rawBody, secret, timestamp);
  }
}
