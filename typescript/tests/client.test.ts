import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

import {
  AuthenticationError,
  KycRequiredError,
  NotFoundError,
  PermissionError,
  RateLimitError,
  RemesitaClient,
  RemesitaError,
  TotpRequiredError,
  ValidationError,
  WebhookVerifier,
  calculateMerchantAmount,
  signPayload,
  verifySignature,
} from '../src/index.js';
import type { HttpRequest, HttpResponse, HttpTransport, Sleeper } from '../src/index.js';

const __dirname = dirname(fileURLToPath(import.meta.url));
const vectorsPath = resolve(__dirname, '../../spec/fixtures/contract-vectors.json');
const vectors = JSON.parse(readFileSync(vectorsPath, 'utf8')) as {
  auth_prefixed_token: {
    serverAccessToken: string;
    expectedHeader: string;
    rawToken: string;
  };
  webhook_hmac: {
    secret: string;
    timestamp: number;
    payload: string;
    rawHex: string;
    stampedHex: string;
    expectedHeader: string;
  };
  endpoints: Array<{ resource: string; method: string; path: string }>;
};

type Responder = HttpResponse | ((req: HttpRequest) => HttpResponse | Promise<HttpResponse>);

function createMockTransport(queue: Responder[] = []) {
  const requests: HttpRequest[] = [];
  const transport: HttpTransport = async (req: HttpRequest): Promise<HttpResponse> => {
    requests.push(req);
    if (queue.length === 0) {
      return { status: 200, headers: { 'content-type': 'application/json' }, body: '{"ok":true}' };
    }
    const next = queue.shift()!;
    return typeof next === 'function' ? next(req) : next;
  };
  return { transport, requests };
}

function createRecordingSleeper() {
  const sleeps: number[] = [];
  const sleeper: Sleeper = async (ms: number) => {
    sleeps.push(ms);
  };
  return { sleeper, sleeps };
}

test('default config and trailing slash stripping', () => {
  const client = new RemesitaClient();
  assert.equal(client.baseUrl, 'https://api.remesita.com');
  assert.equal(client.timeoutMs, 30_000);

  const custom = new RemesitaClient({ baseUrl: 'https://sandbox.remesita.com///' });
  assert.equal(custom.baseUrl, 'https://sandbox.remesita.com');
});

test('bearer token normalization and header deduplication', async () => {
  const authVec = vectors.auth_prefixed_token;
  const mock = createMockTransport([
    { status: 200, headers: {}, body: JSON.stringify({ accessToken: authVec.serverAccessToken, user: { id: 1 } }) },
    { status: 200, headers: {}, body: '{"email":"merchant@example.com"}' },
    { status: 200, headers: {}, body: '{"balance":100}' },
  ]);

  const client = new RemesitaClient({
    apiKey: 'key_1',
    apiSecret: 'sec_1',
    transport: mock.transport,
  });

  const authRes = await client.auth.authenticate();
  assert.equal(authRes.accessToken, authVec.rawToken);
  assert.equal(client.getAccessToken(), authVec.rawToken);

  const me = await client.account.me();
  assert.equal(me.email, 'merchant@example.com');
  assert.equal(mock.requests[1].headers.Authorization, authVec.expectedHeader);

  const client2 = new RemesitaClient({
    accessToken: 'bearer   rms_live_xyz  ',
    transport: mock.transport,
  });
  assert.equal(client2.getAccessToken(), 'rms_live_xyz');
  await client2.account.balance();
  assert.equal(mock.requests[2].headers.Authorization, 'Bearer rms_live_xyz');
});

test('lazy auto-auth and single 401 refresh retry', async () => {
  const mock = createMockTransport([
    { status: 200, headers: {}, body: '{"accessToken":"Bearer token_v1"}' },
    { status: 401, headers: {}, body: '{"error":"Expired"}' },
    { status: 200, headers: {}, body: '{"accessToken":"token_v2"}' },
    { status: 200, headers: {}, body: '{"id":"usr_1"}' },
  ]);

  const client = new RemesitaClient({
    apiKey: 'k',
    apiSecret: 's',
    transport: mock.transport,
  });

  const me = await client.account.me();
  assert.equal(me.id, 'usr_1');
  assert.equal(mock.requests.length, 4);
  assert.equal(mock.requests[1].headers.Authorization, 'Bearer token_v1');
  assert.equal(mock.requests[3].headers.Authorization, 'Bearer token_v2');

  // Persistent 401 after refresh throws AuthenticationError without infinite loop
  const mock2 = createMockTransport([
    { status: 401, headers: {}, body: '{"error":"Expired"}' },
    { status: 200, headers: {}, body: '{"accessToken":"token_v3"}' },
    { status: 401, headers: {}, body: '{"error":"Still unauthorized"}' },
  ]);

  const client2 = new RemesitaClient({
    apiKey: 'k',
    apiSecret: 's',
    accessToken: 'stale',
    transport: mock2.transport,
  });

  await assert.rejects(() => client2.account.me(), (err: unknown) => {
    assert.ok(err instanceof AuthenticationError);
    assert.equal(err.statusCode, 401);
    return true;
  });
  assert.equal(mock2.requests.length, 3);
});

test('429 retry honors Retry-After and throws RateLimitError when exhausted', async () => {
  const mock = createMockTransport([
    { status: 429, headers: { 'Retry-After': '1.5' }, body: '{"error":"Slow down"}' },
    { status: 429, headers: { 'retry-after': '2' }, body: '{"error":"Still busy"}' },
    { status: 200, headers: {}, body: '{"balance":500}' },
  ]);
  const { sleeper, sleeps } = createRecordingSleeper();

  const client = new RemesitaClient({
    accessToken: 'tok',
    maxRetries: 2,
    transport: mock.transport,
    sleeper,
  });

  const res = await client.account.balance();
  assert.equal(res.balance, 500);
  assert.deepEqual(sleeps, [1500, 2000]);

  const mock2 = createMockTransport([
    { status: 429, headers: { 'Retry-After': '3' }, body: '{"error":"Too many"}' },
    { status: 429, headers: { 'Retry-After': '7' }, body: '{"error":"Quota exceeded"}' },
  ]);
  const sleeper2 = createRecordingSleeper();

  const client2 = new RemesitaClient({
    accessToken: 'tok',
    maxRetries: 1,
    transport: mock2.transport,
    sleeper: sleeper2.sleeper,
  });

  await assert.rejects(() => client2.account.balance(), (err: unknown) => {
    assert.ok(err instanceof RateLimitError);
    assert.equal(err.statusCode, 429);
    assert.equal(err.retryAfter, 7);
    return true;
  });
  assert.deepEqual(sleeper2.sleeps, [3000]);
});

test('typed errors and soft-200 error handling', async () => {
  const cases: Array<[number, string, new (...args: never[]) => RemesitaError]> = [
    [400, '{"error":"Bad input"}', ValidationError],
    [422, '{"error":"Unprocessable"}', ValidationError],
    [401, '{"error":"Unauthorized"}', AuthenticationError],
    [403, '{"error":"Forbidden"}', PermissionError],
    [403, '{"code":"KYC_REQUIRED","error":"KYC required"}', KycRequiredError],
    [404, '{"error":"Not found"}', NotFoundError],
    [511, '{"error":"TOTP required"}', TotpRequiredError],
    [500, '{"error":"Server error"}', RemesitaError],
    [200, '{"success":false,"error":"Insufficient funds","errorCode":42}', RemesitaError],
    [200, '{"success":false,"code":"KYC_REQUIRED","error":"Verify KYC"}', KycRequiredError],
  ];

  for (const [status, body, ErrorCtor] of cases) {
    const mock = createMockTransport([{ status, headers: {}, body }]);
    const client = new RemesitaClient({ accessToken: 'tok', transport: mock.transport });
    await assert.rejects(
      () => client.orders.budget({ sku: 'TEST', recipientAmount: 10 }),
      (err: unknown) => {
        assert.ok(err instanceof ErrorCtor, `Expected ${ErrorCtor.name} for HTTP ${status}`);
        return true;
      }
    );
  }
});

test('paymentAuth.initiate normalizes feeAssumedBy and accepts HTTP 203', async () => {
  const mock = createMockTransport([
    { status: 200, headers: {}, body: '{"status":"processing","feeAassumedBy":"collector"}' },
    { status: 203, headers: {}, body: '{"status":"2fa_required","options":["sms","email"],"paymentSession":"ps_1"}' },
  ]);

  const client = new RemesitaClient({ accessToken: 'tok', transport: mock.transport });
  const res1 = await client.paymentAuth.initiate({
    businessUnitId: 'bu_1',
    concept: 'Order #1',
    account: 'RM111',
    feeAassumedBy: 'collector',
  });
  assert.equal(res1.feeAssumedBy, 'collector');

  const sentBody = JSON.parse(mock.requests[0].body ?? '{}') as Record<string, unknown>;
  assert.equal(sentBody.feeAssumedBy, 'collector');
  assert.equal('feeAassumedBy' in sentBody, false);

  const res2 = await client.paymentAuth.initiate({
    businessUnitId: 'bu_1',
    concept: 'Order #2',
    account: 'RM111',
  });
  assert.equal(res2.status, '2fa_required');
  assert.equal(res2.paymentSession, 'ps_1');
});

test('wallet.transfer sends optional TOTP headers', async () => {
  const mock = createMockTransport([{ status: 200, headers: {}, body: '{"tid":"tx_99","status":"completed"}' }]);
  const client = new RemesitaClient({ accessToken: 'tok', transport: mock.transport });

  const res = await client.wallet.transfer(
    'usr_dest',
    { amount: 50, memo: 'Lunch' },
    {
      'x-totp-code': '123456',
      'x-totp-seed': 'seed_abc',
      'x-transfer-autorization-code': 'auth_xyz',
    }
  );

  assert.equal(res.tid, 'tx_99');
  assert.equal(mock.requests[0].headers['x-totp-code'], '123456');
  assert.equal(mock.requests[0].headers['x-totp-seed'], 'seed_abc');
  assert.equal(mock.requests[0].headers['x-transfer-autorization-code'], 'auth_xyz');
});

test('all 24 operations match contract vectors', async () => {
  const mock = createMockTransport();
  const client = new RemesitaClient({
    baseUrl: 'https://api.remesita.com/',
    apiKey: 'key_1',
    apiSecret: 'sec_1',
    accessToken: 'tok_1',
    transport: mock.transport,
  });

  // 1. auth
  await client.auth.authenticate();
  // 2-7. account
  await client.account.me();
  await client.account.updateProfile({ name: 'Jane' });
  await client.account.listBusinesses();
  await client.account.lookupCode('REF123');
  await client.account.balance();
  await client.account.limits('en');
  // 8-10. paymentLinks
  await client.paymentLinks.create({ concept: 'Test', amount: 10 });
  await client.paymentLinks.list('bu_1', { pg: 2, pgSize: 10 });
  await client.paymentLinks.delete('bu_1', 'lnk_1');
  // 11-14. paymentAuth
  await client.paymentAuth.initiate({ businessUnitId: 'bu_1', concept: 'Pay', account: 'acc_1' });
  await client.paymentAuth.initAuthorization({ businessUnitId: 'bu_1', account: 'acc_1' });
  await client.paymentAuth.requestCode({ paymentSession: 'ps_1', channel: 'sms' });
  await client.paymentAuth.validateCode({
    paymentSession: 'ps_1',
    paymentAuthorizationToken: 'pat_1',
    code: '000000',
  });
  // 15-19. orders
  await client.orders.create({
    businessUnitId: 'bu_1',
    sku: 'SKU1',
    recipientAmount: 25,
    recipientAccount: 'acc',
    recipientName: 'Bob',
    recipientPhone: '+15551234',
  });
  await client.orders.get('ORD-123');
  await client.orders.budget({ sku: 'SKU1', recipientAmount: 25 });
  await client.orders.listP2p({ pg: 1, pgSize: 20 });
  await client.orders.deliveryZones('CU', { currency: 'USD' });
  // 20-24. wallet
  await client.wallet.get();
  await client.wallet.transactions(1, 25, { currency: 'USD' });
  await client.wallet.exportTransactions({ format: 'csv' });
  await client.wallet.transfer('uid_1', { amount: 10 });
  await client.wallet.cancelTransfer('tid_1');

  assert.equal(mock.requests.length, 24);
  assert.equal(vectors.endpoints.length, 24);

  vectors.endpoints.forEach((ep, idx) => {
    const req = mock.requests[idx];
    const parsed = new URL(req.url);
    const pattern = new RegExp(`^${ep.path.replace(/\{[^}]+\}/g, '[^/?]+')}$`);
    assert.equal(req.method, ep.method, `Mismatch HTTP method at index ${idx} (${ep.path})`);
    assert.match(parsed.pathname, pattern, `Mismatch path at index ${idx}`);
  });

  assert.match(mock.requests[6].url, /locale=en/);
  assert.match(mock.requests[8].url, /pg=2&pgSize=10/);
  assert.match(mock.requests[18].url, /currency=USD/);
  assert.match(mock.requests[20].url, /currency=USD/);

  // Public deliveryZones works without credentials
  const unauthMock = createMockTransport();
  const unauthClient = new RemesitaClient({ transport: unauthMock.transport });
  await unauthClient.orders.deliveryZones('CU');
  assert.equal(unauthMock.requests[0].headers.Authorization, undefined);
});

test('calculateMerchantAmount computes split net amounts', () => {
  assert.equal(calculateMerchantAmount(100, []), 100);
  assert.equal(
    RemesitaClient.calculateMerchantAmount(100, [
      { account: 'acc_1', fixed_amount: 10 },
      { account: 'acc_2', percentage_amount: 25 },
    ]),
    65
  );
  assert.equal(
    calculateMerchantAmount(100, [{ account: 'acc_1', percentage_amount: 33.33 }]),
    66.67
  );
  assert.equal(
    calculateMerchantAmount(50, [{ account: 'acc_1', fixed_amount: 60 }]),
    0
  );
});

test('webhook HMAC signing and verification against contract vectors', () => {
  const { secret, timestamp, payload, rawHex, expectedHeader } = vectors.webhook_hmac;

  assert.equal(signPayload(payload, secret), rawHex);
  assert.equal(WebhookVerifier.signPayload(payload, secret, timestamp), expectedHeader);

  assert.equal(verifySignature(payload, expectedHeader, secret, 300, timestamp + 10), true);
  assert.equal(verifySignature(payload, expectedHeader, secret, 300, timestamp + 301), false);
  assert.equal(verifySignature(payload, expectedHeader, secret, 0, timestamp + 99999), true);
  assert.equal(WebhookVerifier.verifySignature(payload, rawHex, secret), true);
  assert.equal(verifySignature(`${payload} `, expectedHeader, secret, 300, timestamp), false);
  assert.equal(verifySignature(payload, expectedHeader, 'wrong_secret', 300, timestamp), false);
  assert.equal(verifySignature(payload, 't=abc,v1=deadbeef', secret, 300, timestamp), false);
  assert.equal(verifySignature(payload, '', secret), false);
});
