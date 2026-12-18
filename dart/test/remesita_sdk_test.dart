import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../lib/remesita_sdk.dart';

typedef TestFn = FutureOr<void> Function();

class _TestCase {
  final String name;
  final TestFn fn;
  const _TestCase(this.name, this.fn);
}

class _RecordedRequest {
  final String method;
  final Uri uri;
  final Map<String, String> headers;
  final String? body;
  final Duration timeout;

  const _RecordedRequest({
    required this.method,
    required this.uri,
    required this.headers,
    required this.body,
    required this.timeout,
  });

  Map<String, dynamic>? get jsonBody =>
      body == null ? null : jsonDecode(body!) as Map<String, dynamic>;
}

typedef TransportHandler = FutureOr<HttpResponseData> Function(
  HttpRequestData request,
  int callIndex,
);

class _MockTransport implements RemesitaTransport {
  final TransportHandler handler;
  final List<_RecordedRequest> requests = <_RecordedRequest>[];
  bool closed = false;

  _MockTransport(this.handler);

  @override
  Future<HttpResponseData> send(HttpRequestData request) async {
    requests.add(
      _RecordedRequest(
        method: request.method,
        uri: request.uri,
        headers: Map<String, String>.from(request.headers),
        body: request.body,
        timeout: request.timeout,
      ),
    );
    return await handler(request, requests.length - 1);
  }

  @override
  void close() {
    closed = true;
  }
}

HttpResponseData _jsonResponse(
  Object body, {
  int statusCode = 200,
  Map<String, String> headers = const <String, String>{},
}) {
  return HttpResponseData(
    statusCode: statusCode,
    headers: headers.map((k, v) => MapEntry(k.toLowerCase(), v)),
    body: jsonEncode(body),
  );
}

void _expect(bool condition, String message) {
  if (!condition) {
    throw AssertionError(message);
  }
}

void _expectEquals(Object? actual, Object? expected, [String? context]) {
  if (actual != expected) {
    throw AssertionError(
      '${context != null ? '$context: ' : ''}Expected <$expected>, got <$actual>',
    );
  }
}

Future<void> _expectThrows<T extends Object>(
  Future<void> Function() action, {
  void Function(T error)? verify,
}) async {
  try {
    await action();
  } catch (err) {
    if (err is T) {
      verify?.call(err);
      return;
    }
    throw AssertionError('Expected exception of type $T, got ${err.runtimeType}: $err');
  }
  throw AssertionError('Expected exception of type $T, but nothing was thrown.');
}

Future<void> main() async {
  final tests = <_TestCase>[
    _TestCase('baseUrl defaults and strips trailing slashes', () {
      final defaultClient = RemesitaClient(accessToken: 'tok');
      _expectEquals(defaultClient.baseUrl, 'https://api.remesita.com');
      defaultClient.close();

      final customClient = RemesitaClient(
        baseUrl: 'https://sandbox.remesita.com///',
        accessToken: 'tok',
      );
      _expectEquals(customClient.baseUrl, 'https://sandbox.remesita.com');
      customClient.close();
    }),

    _TestCase('Bearer token normalization strips duplicate prefixes', () async {
      final transport = _MockTransport((req, _) {
        if (req.uri.path == '/rest/v1/auth') {
          return _jsonResponse(<String, dynamic>{
            'accessToken': 'Bearer rms_live_abc123',
            'user': <String, dynamic>{'id': 1},
          });
        }
        return _jsonResponse(<String, dynamic>{'id': 1, 'name': 'Test User'});
      });

      final client = RemesitaClient(
        apiKey: 'key_1',
        apiSecret: 'sec_1',
        transport: transport,
      );

      final auth = await client.auth.authenticate();
      _expectEquals(auth.accessToken, 'rms_live_abc123');
      _expectEquals(client.accessToken, 'rms_live_abc123');

      await client.account.getProfile();
      _expectEquals(
        transport.requests[1].headers['Authorization'],
        'Bearer rms_live_abc123',
        'single Bearer header',
      );

      client.setAccessToken('bearer   Bearer  rms_live_abc123');
      _expectEquals(client.accessToken, 'rms_live_abc123');
      client.close();
    }),

    _TestCase('Lazy auto-auth and single 401 refresh retry', () async {
      var authCalls = 0;
      var meCalls = 0;
      final transport = _MockTransport((req, _) {
        if (req.uri.path == '/rest/v1/auth') {
          authCalls++;
          return _jsonResponse(<String, dynamic>{
            'accessToken': authCalls == 1 ? 'Bearer tok_1' : 'tok_2',
          });
        }
        if (req.uri.path == '/rest/v1/me') {
          meCalls++;
          if (meCalls == 1) {
            return _jsonResponse(
              <String, dynamic>{'error': 'Token expired'},
              statusCode: 401,
            );
          }
          return _jsonResponse(<String, dynamic>{'id': 42, 'email': 'a@b.com'});
        }
        return _jsonResponse(<String, dynamic>{}, statusCode: 404);
      });

      final client = RemesitaClient(
        apiKey: 'k',
        apiSecret: 's',
        transport: transport,
      );

      final profile = await client.account.getProfile();
      _expectEquals(profile['id'], 42);
      _expectEquals(authCalls, 2, 'lazy auth + single 401 re-auth');
      _expectEquals(meCalls, 2);
      _expectEquals(transport.requests.last.headers['Authorization'], 'Bearer tok_2');
      client.close();
    }),

    _TestCase('401 retry stops after one attempt and throws AuthenticationException', () async {
      var authCalls = 0;
      final transport = _MockTransport((req, _) {
        if (req.uri.path == '/rest/v1/auth') {
          authCalls++;
          return _jsonResponse(<String, dynamic>{'accessToken': 'tok_$authCalls'});
        }
        return _jsonResponse(<String, dynamic>{'error': 'Still unauthorized'}, statusCode: 401);
      });

      final client = RemesitaClient(
        apiKey: 'k',
        apiSecret: 's',
        accessToken: 'stale',
        transport: transport,
      );

      await _expectThrows<AuthenticationException>(
        () => client.account.getProfile(),
        verify: (err) => _expectEquals(err.statusCode, 401),
      );
      _expectEquals(authCalls, 1);
      client.close();
    }),

    _TestCase('429 bounded retry honors Retry-After and throws RateLimitException when exhausted', () async {
      final sleeps = <Duration>[];
      var attempt = 0;
      final transport = _MockTransport((req, _) {
        attempt++;
        if (attempt <= 2) {
          return _jsonResponse(
            <String, dynamic>{'error': 'Too many requests'},
            statusCode: 429,
            headers: <String, String>{'Retry-After': '2'},
          );
        }
        return _jsonResponse(<String, dynamic>{'usd': 100});
      });

      final client = RemesitaClient(
        accessToken: 'tok',
        maxRetries: 2,
        transport: transport,
        sleeper: (d) async => sleeps.add(d),
      );

      final bal = await client.account.getBalance();
      _expectEquals(bal['usd'], 100);
      _expectEquals(sleeps.length, 2);
      _expectEquals(sleeps[0], const Duration(seconds: 2));
      _expectEquals(sleeps[1], const Duration(seconds: 2));

      // Now exhaust retries
      attempt = 0;
      final exhaustTransport = _MockTransport(
        (_, __) => _jsonResponse(
          <String, dynamic>{'error': 'Quota exceeded', 'code': 'RATE_LIMIT'},
          statusCode: 429,
          headers: <String, String>{'Retry-After': '5'},
        ),
      );
      final exhaustClient = RemesitaClient(
        accessToken: 'tok',
        maxRetries: 1,
        transport: exhaustTransport,
        sleeper: (d) async => sleeps.add(d),
      );

      await _expectThrows<RateLimitException>(
        () => exhaustClient.account.getBalance(),
        verify: (err) {
          _expectEquals(err.statusCode, 429);
          _expectEquals(err.retryAfter, const Duration(seconds: 5));
          _expectEquals(err.retryAfterSeconds, 5);
        },
      );
      _expectEquals(exhaustTransport.requests.length, 2);
      client.close();
      exhaustClient.close();
    }),

    _TestCase('Typed HTTP error hierarchy and soft-200 error handling', () async {
      final cases = <Map<String, dynamic>>[
        <String, dynamic>{'status': 400, 'body': <String, dynamic>{'error': 'Bad input'}, 'type': 'validation'},
        <String, dynamic>{'status': 422, 'body': <String, dynamic>{'error': 'Invalid SKU', 'field': 'sku'}, 'type': 'validation'},
        <String, dynamic>{'status': 401, 'body': <String, dynamic>{'error': 'Unauthorized'}, 'type': 'auth'},
        <String, dynamic>{'status': 403, 'body': <String, dynamic>{'error': 'Forbidden'}, 'type': 'perm'},
        <String, dynamic>{'status': 403, 'body': <String, dynamic>{'error': 'KYC required', 'code': 'KYC_REQUIRED'}, 'type': 'kyc'},
        <String, dynamic>{'status': 404, 'body': <String, dynamic>{'error': 'Missing'}, 'type': 'notfound'},
        <String, dynamic>{'status': 511, 'body': <String, dynamic>{'error': 'TOTP required'}, 'type': 'totp'},
        <String, dynamic>{'status': 200, 'body': <String, dynamic>{'success': false, 'code': 'KYC_REQUIRED', 'errorCode': 403, 'error': 'Verify KYC'}, 'type': 'kyc'},
        <String, dynamic>{'status': 200, 'body': <String, dynamic>{'success': false, 'error': 'Generic failure'}, 'type': 'base'},
      ];

      for (final c in cases) {
        final transport = _MockTransport(
          (_, __) => _jsonResponse(c['body'] as Object, statusCode: c['status'] as int),
        );
        final client = RemesitaClient(accessToken: 'tok', transport: transport);

        try {
          await client.account.getProfile();
          throw AssertionError('Expected exception for case $c');
        } catch (err) {
          switch (c['type']) {
            case 'validation':
              _expect(err is ValidationException, 'Expected ValidationException, got $err');
              break;
            case 'auth':
              _expect(err is AuthenticationException, 'Expected AuthenticationException, got $err');
              break;
            case 'perm':
              _expect(err is PermissionException && err is! KycRequiredException, 'Expected PermissionException, got $err');
              break;
            case 'kyc':
              _expect(err is KycRequiredException, 'Expected KycRequiredException, got $err');
              final PermissionException asPermission = err as KycRequiredException;
              _expect(asPermission.statusCode == 403, 'KycRequiredException should have statusCode 403');
              break;
            case 'notfound':
              _expect(err is NotFoundException, 'Expected NotFoundException, got $err');
              break;
            case 'totp':
              _expect(err is TotpRequiredException, 'Expected TotpRequiredException, got $err');
              break;
            default:
              _expect(err is RemesitaException, 'Expected RemesitaException, got $err');
          }
        } finally {
          client.close();
        }
      }
    }),

    _TestCase('paymentAuth.initiate normalizes feeAssumedBy from feeAassumedBy', () async {
      final transport = _MockTransport((req, idx) {
        if (idx == 0) {
          return _jsonResponse(<String, dynamic>{
            'status': 'processing',
            'order': 'RM999',
            'feeAassumedBy': 'collector',
            'fee': 2.5,
            'totalAmount': 50.0,
          });
        }
        return _jsonResponse(<String, dynamic>{
          'status': 'processing',
          'order': 'RM1000',
          'feeAssumedBy': 'payer',
          'feeAassumedBy': 'collector',
        });
      });

      final client = RemesitaClient(accessToken: 'tok', transport: transport);

      final r1 = await client.paymentAuth.initiate(
        businessUnitId: 'biz_1',
        concept: 'Order 1',
        account: 'W123',
        amount: 50.0,
      );
      _expectEquals(r1.feeAssumedBy, 'collector');
      _expectEquals(r1.raw['feeAssumedBy'], 'collector');

      final r2 = await client.paymentAuth.initiate(
        businessUnitId: 'biz_1',
        concept: 'Order 2',
        account: 'W123',
        amount: 50.0,
      );
      _expectEquals(r2.feeAssumedBy, 'payer');
      client.close();
    }),

    _TestCase('calculateMerchantAmount computes collector gross-up and payer pass-through', () {
      final collectorCalc = calculateMerchantAmount(
        desiredNetAmount: 100.0,
        fixFee: 1.0,
        percentFee: 0.05,
        feeAssumedBy: 'collector',
      );
      _expectEquals(collectorCalc.chargeAmount, 106.32);
      _expectEquals(collectorCalc.netAmount, 100.0);
      _expectEquals(collectorCalc.fee, 6.32);
      _expectEquals(collectorCalc.payerTotal, 106.32);

      final client = RemesitaClient(accessToken: 'tok');
      final payerCalc = client.calculateMerchantAmount(
        desiredNetAmount: 100.0,
        fixFee: 1.0,
        percentFee: 0.05,
        feeAssumedBy: 'payer',
      );
      _expectEquals(payerCalc.chargeAmount, 100.0);
      _expectEquals(payerCalc.netAmount, 100.0);
      _expectEquals(payerCalc.fee, 6.0);
      _expectEquals(payerCalc.payerTotal, 106.0);
      client.close();
    }),

    _TestCase('WebhookVerifier matches spec/fixtures/contract-vectors.json exactly', () async {
      final vectorsFile = File('../spec/fixtures/contract-vectors.json');
      _expect(vectorsFile.existsSync(), 'contract-vectors.json should exist at ../spec/fixtures/contract-vectors.json');
      final vectors = jsonDecode(await vectorsFile.readAsString()) as Map<String, dynamic>;
      final hmacVec = vectors['webhook_hmac'] as Map<String, dynamic>;

      final secret = hmacVec['secret'] as String;
      final timestamp = hmacVec['timestamp'] as int;
      final payload = hmacVec['payload'] as String;
      final rawHex = hmacVec['rawHex'] as String;
      final stampedHex = hmacVec['stampedHex'] as String;
      final expectedHeader = hmacVec['expectedHeader'] as String;

      _expectEquals(
        WebhookVerifier.signPayload(payload, secret, raw: true),
        rawHex,
        'rawHex',
      );
      _expectEquals(
        WebhookVerifier.signPayload(payload, secret, timestamp: timestamp),
        expectedHeader,
        'expectedHeader',
      );
      _expect(expectedHeader.contains(stampedHex), 'stampedHex in header');

      _expect(
        WebhookVerifier.verifySignature(
          payload,
          expectedHeader,
          secret,
          toleranceSeconds: 300,
          nowTimestamp: timestamp + 60,
        ),
        'timestamped signature valid within tolerance',
      );
      _expect(
        !WebhookVerifier.verifySignature(
          payload,
          expectedHeader,
          secret,
          toleranceSeconds: 300,
          nowTimestamp: timestamp + 301,
        ),
        'timestamped signature rejected outside tolerance',
      );
      _expect(
        WebhookVerifier.verifySignature(payload, rawHex, secret),
        'raw hex signature valid',
      );
      _expect(
        !WebhookVerifier.verifySignature('$payload ', expectedHeader, secret, nowTimestamp: timestamp),
        'tampered payload rejected',
      );
      _expect(
        !WebhookVerifier.verifySignature(payload, expectedHeader, 'wrong_secret', nowTimestamp: timestamp),
        'wrong secret rejected',
      );
    }),

    _TestCase('All 24 endpoints across 6 resources emit exact methods, paths, params, and headers', () async {
      final transport = _MockTransport((req, _) {
        if (req.uri.path == '/rest/v1/auth') {
          return _jsonResponse(<String, dynamic>{'accessToken': 'tok_all'});
        }
        if (req.uri.path == '/rest/v1/business') {
          return _jsonResponse(<Map<String, dynamic>>[
            <String, dynamic>{'id': 'biz_1', 'name': 'Demo'}
          ]);
        }
        if (req.uri.path == '/rest/v1/payment/initiate') {
          return _jsonResponse(<String, dynamic>{'status': 'approved', 'feeAssumedBy': 'payer'});
        }
        if (req.uri.path == '/rest/v1/payment/authorization/init') {
          return _jsonResponse(<String, dynamic>{'status': '2fa_required', 'paymentSession': 'ps_1'}, statusCode: 203);
        }
        if (req.uri.path == '/rest/v1/operation/delivery-zone/CU') {
          return _jsonResponse(<Map<String, dynamic>>[
            <String, dynamic>{'city': 'Havana'}
          ]);
        }
        return _jsonResponse(<String, dynamic>{'ok': true});
      });

      final client = RemesitaClient(
        apiKey: 'k1',
        apiSecret: 's1',
        transport: transport,
      );

      // 1. auth
      await client.auth.authenticate();
      // 2-7. account
      await client.account.getProfile();
      await client.account.updateProfile(name: 'Jane', gender: 'F', countryIso: 'US', phone: '+15550001111');
      final businesses = await client.account.listBusinesses();
      _expectEquals(businesses.length, 1);
      await client.account.lookupByCode('REF 123');
      await client.account.getBalance();
      await client.account.getLimits(locale: 'en');
      // 8-10. paymentLinks
      await client.paymentLinks.create(concept: 'Invoice', businessUnitId: 'biz_1', amount: 25.0, feeAssumedBy: 'payer');
      await client.paymentLinks.list('biz_1', pg: 2, pgSize: 10);
      await client.paymentLinks.delete('biz_1', 'link_9');
      // 11-14. paymentAuth
      await client.paymentAuth.initiate(businessUnitId: 'biz_1', concept: 'Charge', account: 'W1', amount: 10.0);
      await client.paymentAuth.initAuthorization(businessUnitId: 'biz_1', account: 'W1');
      await client.paymentAuth.requestCode(paymentSession: 'ps_1', channel: 'telegram');
      await client.paymentAuth.validateCode(paymentSession: 'ps_1', paymentAuthorizationToken: 'pat_1', code: '123456');
      // 15-19. orders
      await client.orders.create(
        businessUnitId: 'biz_1',
        sku: 'REMIT',
        recipientAmount: 50.0,
        recipientAccount: 'ACC1',
        recipientName: 'John',
        recipientPhone: '+5355500011',
      );
      await client.orders.get('RM123');
      await client.orders.quote(sku: 'REMIT', recipientAmount: 50.0, businessUnitId: 'biz_1');
      await client.orders.listP2p(pg: 1, pgSize: 20, start: '2026-01-01', end: '2026-01-31');
      await client.orders.getDeliveryZones('CU', currency: 'USD', sku: 'CASH');
      // 20-24. wallet
      await client.wallet.getSummary();
      await client.wallet.listTransactions(pg: 2, pgSize: 15, currency: 'USD', q: 'coffee');
      await client.wallet.exportTransactions(format: 'csv', email: 'ops@example.com');
      await client.wallet.transfer(
        'usr_9',
        amount: 12.5,
        memo: 'Lunch',
        speed: 'express',
        totpCode: '654321',
        totpSeed: 'seed_abc',
        transferAuthorizationCode: 'tac_xyz',
      );
      await client.wallet.cancelTransfer('tx_77');

      final expected = <List<String>>[
        ['POST', '/rest/v1/auth'],
        ['GET', '/rest/v1/me'],
        ['PATCH', '/rest/v1/me'],
        ['GET', '/rest/v1/business'],
        ['GET', '/rest/v1/user/lookup-code/REF%20123'],
        ['GET', '/rest/v1/balance'],
        ['GET', '/rest/v1/limits'],
        ['POST', '/rest/v1/payment-link'],
        ['GET', '/rest/v1/payment/biz_1/links'],
        ['DELETE', '/rest/v1/payment/biz_1/link/link_9'],
        ['POST', '/rest/v1/payment/initiate'],
        ['POST', '/rest/v1/payment/authorization/init'],
        ['POST', '/rest/v1/payment/authorization/request'],
        ['POST', '/rest/v1/payment/authorization/validate'],
        ['PUT', '/rest/v1/operation/order'],
        ['GET', '/rest/v1/operation/order/RM123'],
        ['POST', '/rest/v1/operation/budget'],
        ['GET', '/rest/v1/operation/p2p'],
        ['GET', '/rest/v1/operation/delivery-zone/CU'],
        ['GET', '/rest/v1/wallet'],
        ['GET', '/rest/v1/wallet/transactions/2/15'],
        ['POST', '/rest/v1/wallet/transactions/export'],
        ['POST', '/rest/v1/wallet/transfer/usr_9'],
        ['DELETE', '/rest/v1/wallet/transfer/tx_77/cancel'],
      ];

      _expectEquals(transport.requests.length, 24, 'all 24 operations invoked');
      for (var i = 0; i < expected.length; i++) {
        _expectEquals(transport.requests[i].method, expected[i][0], 'method #$i');
        _expectEquals(transport.requests[i].uri.path, expected[i][1], 'path #$i');
      }

      // Check delivery-zone omitted Authorization and included query params
      final deliveryReq = transport.requests[18];
      _expect(!deliveryReq.headers.containsKey('Authorization'), 'public delivery-zone skips auth');
      _expectEquals(deliveryReq.uri.queryParameters['currency'], 'USD');
      _expectEquals(deliveryReq.uri.queryParameters['sku'], 'CASH');

      // Check wallet.transfer TOTP headers
      final transferReq = transport.requests[22];
      _expectEquals(transferReq.headers['x-totp-code'], '654321');
      _expectEquals(transferReq.headers['x-totp-seed'], 'seed_abc');
      _expectEquals(transferReq.headers['x-transfer-autorization-code'], 'tac_xyz');

      client.close();
      _expect(transport.closed, 'transport closed');
    }),
  ];

  var passed = 0;
  for (final t in tests) {
    try {
      await t.fn();
      passed++;
      stdout.writeln('PASS: ${t.name}');
    } catch (err, st) {
      stderr.writeln('FAIL: ${t.name}\n$err\n$st');
      exitCode = 1;
    }
  }

  stdout.writeln('Summary: $passed/${tests.length} tests passed.');
}
