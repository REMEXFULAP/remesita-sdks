<?php

declare(strict_types=1);

namespace Remesita\Tests;

use PHPUnit\Framework\TestCase;
use Remesita\Config;
use Remesita\Exceptions\AuthenticationException;
use Remesita\Exceptions\KycRequiredException;
use Remesita\Exceptions\NotFoundException;
use Remesita\Exceptions\PermissionException;
use Remesita\Exceptions\RateLimitException;
use Remesita\Exceptions\RemesitaException;
use Remesita\Exceptions\TotpRequiredException;
use Remesita\Exceptions\ValidationException;
use Remesita\Http\HttpResponse;
use Remesita\Http\HttpTransportInterface;
use Remesita\Http\SleeperInterface;
use Remesita\RemesitaClient;
use Remesita\Webhooks\WebhookVerifier;

class MockTransport implements HttpTransportInterface
{
    /** @var array<int, array<string, mixed>> */
    public array $requests = [];
    /** @var array<int, callable|HttpResponse> */
    private array $queue = [];

    /**
     * @param callable|HttpResponse $responder
     */
    public function push($responder): void
    {
        $this->queue[] = $responder;
    }

    /**
     * @param array<string, string> $headers
     */
    public function send(string $method, string $url, array $headers, ?string $body, float $timeout): HttpResponse
    {
        $this->requests[] = [
            'method' => $method,
            'url' => $url,
            'headers' => $headers,
            'body' => $body,
            'timeout' => $timeout,
        ];

        if ($this->queue === []) {
            return new HttpResponse(200, ['content-type' => 'application/json'], '{"ok":true}');
        }

        $next = array_shift($this->queue);
        if (is_callable($next)) {
            return $next($method, $url, $headers, $body, $timeout);
        }

        return $next;
    }
}

class RecordingSleeper implements SleeperInterface
{
    /** @var array<int, float> */
    public array $sleeps = [];

    public function sleep(float $seconds): void
    {
        $this->sleeps[] = $seconds;
    }
}

class RemesitaClientTest extends TestCase
{
    /**
     * @return array<string, mixed>
     */
    private function loadVectors(): array
    {
        $path = dirname(__DIR__, 2) . '/spec/fixtures/contract-vectors.json';
        $raw = file_get_contents($path);
        self::assertNotFalse($raw);
        $decoded = json_decode((string) $raw, true);
        self::assertIsArray($decoded);
        return $decoded;
    }

    public function testDefaultConfigAndTrailingSlashStripping(): void
    {
        $client = new RemesitaClient();
        self::assertSame('https://api.remesita.com', $client->getConfig()->getBaseUrl());
        self::assertSame(30.0, $client->getConfig()->getTimeout());

        $custom = new RemesitaClient(['baseUrl' => 'https://sandbox.remesita.com///']);
        self::assertSame('https://sandbox.remesita.com', $custom->getConfig()->getBaseUrl());
    }

    public function testBearerTokenNormalizationAndHeaderDeduplication(): void
    {
        $vectors = $this->loadVectors();
        $authVector = $vectors['auth_prefixed_token'];

        $transport = new MockTransport();
        $transport->push(new HttpResponse(200, [], json_encode([
            'accessToken' => $authVector['serverAccessToken'],
            'user' => ['id' => 1],
        ])));
        $transport->push(new HttpResponse(200, [], '{"email":"merchant@example.com"}'));

        $client = new RemesitaClient([
            'apiKey' => 'key_123',
            'apiSecret' => 'sec_456',
            'transport' => $transport,
        ]);

        $authResult = $client->auth->authenticate();
        self::assertSame($authVector['rawToken'], $authResult['accessToken']);
        self::assertSame($authVector['rawToken'], $client->getAccessToken());

        $me = $client->account->me();
        self::assertSame('merchant@example.com', $me['email']);
        self::assertCount(2, $transport->requests);
        self::assertSame($authVector['expectedHeader'], $transport->requests[1]['headers']['Authorization']);

        // Lowercase "bearer " passed directly via config must also normalize cleanly.
        $client2 = new RemesitaClient([
            'accessToken' => 'bearer   rms_live_xyz  ',
            'transport' => $transport,
        ]);
        self::assertSame('rms_live_xyz', $client2->getAccessToken());
        $client2->account->balance();
        self::assertSame('Bearer rms_live_xyz', $transport->requests[2]['headers']['Authorization']);
    }

    public function testLazyAutoAuthAndSingle401RefreshRetry(): void
    {
        $transport = new MockTransport();
        // 1. Lazy auth
        $transport->push(new HttpResponse(200, [], '{"accessToken":"Bearer token_v1"}'));
        // 2. First /me returns 401
        $transport->push(new HttpResponse(401, [], '{"error":"Token expired"}'));
        // 3. Re-auth
        $transport->push(new HttpResponse(200, [], '{"accessToken":"token_v2"}'));
        // 4. Retry /me succeeds
        $transport->push(new HttpResponse(200, [], '{"id":"usr_1"}'));

        $client = new RemesitaClient([
            'apiKey' => 'k',
            'apiSecret' => 's',
            'transport' => $transport,
        ]);

        $me = $client->account->me();
        self::assertSame('usr_1', $me['id']);
        self::assertCount(4, $transport->requests);
        self::assertSame('Bearer token_v1', $transport->requests[1]['headers']['Authorization']);
        self::assertSame('Bearer token_v2', $transport->requests[3]['headers']['Authorization']);

        // If retry also returns 401, do not loop infinitely -> throw AuthenticationException.
        $transport2 = new MockTransport();
        $transport2->push(new HttpResponse(401, [], '{"error":"Still unauthorized"}'));
        $transport2->push(new HttpResponse(200, [], '{"accessToken":"token_v3"}'));
        $transport2->push(new HttpResponse(401, [], '{"error":"Bad credentials"}'));

        $client2 = new RemesitaClient([
            'apiKey' => 'k',
            'apiSecret' => 's',
            'accessToken' => 'stale',
            'transport' => $transport2,
        ]);

        $thrown = null;
        try {
            $client2->account->me();
        } catch (AuthenticationException $e) {
            $thrown = $e;
        }
        self::assertInstanceOf(AuthenticationException::class, $thrown);
        self::assertSame(401, $thrown->getStatusCode());
        self::assertCount(3, $transport2->requests);
    }

    public function testRateLimitRetryHonorsRetryAfterAndThrowsWhenExhausted(): void
    {
        $transport = new MockTransport();
        $sleeper = new RecordingSleeper();

        $transport->push(new HttpResponse(429, ['Retry-After' => '1.5'], '{"error":"Slow down"}'));
        $transport->push(new HttpResponse(429, ['retry-after' => '2'], '{"error":"Still busy"}'));
        $transport->push(new HttpResponse(200, [], '{"balance":500}'));

        $client = new RemesitaClient([
            'accessToken' => 'tok',
            'maxRetries' => 2,
            'transport' => $transport,
            'sleeper' => $sleeper,
        ]);

        $res = $client->account->balance();
        self::assertSame(500, $res['balance']);
        self::assertSame([1.5, 2.0], $sleeper->sleeps);

        // Exhausted retries -> RateLimitException with retryAfter
        $transport2 = new MockTransport();
        $sleeper2 = new RecordingSleeper();
        $transport2->push(new HttpResponse(429, ['Retry-After' => '3'], '{"error":"Too many"}'));
        $transport2->push(new HttpResponse(429, ['Retry-After' => '7'], '{"error":"Quota exceeded"}'));

        $client2 = new RemesitaClient([
            'accessToken' => 'tok',
            'maxRetries' => 1,
            'transport' => $transport2,
            'sleeper' => $sleeper2,
        ]);

        $thrown = null;
        try {
            $client2->account->balance();
        } catch (RateLimitException $e) {
            $thrown = $e;
        }
        self::assertInstanceOf(RateLimitException::class, $thrown);
        self::assertSame(429, $thrown->getStatusCode());
        self::assertSame(7.0, $thrown->getRetryAfter());
        self::assertSame([3.0], $sleeper2->sleeps);
    }

    public function testTypedExceptionsAndSoft200Errors(): void
    {
        $cases = [
            [400, '{"error":"Invalid amount"}', ValidationException::class],
            [422, '{"error":"Validation failed"}', ValidationException::class],
            [401, '{"error":"Unauthorized"}', AuthenticationException::class],
            [403, '{"error":"Forbidden"}', PermissionException::class],
            [403, '{"code":"KYC_REQUIRED","error":"KYC required"}', KycRequiredException::class],
            [404, '{"error":"Not found"}', NotFoundException::class],
            [511, '{"error":"TOTP required"}', TotpRequiredException::class],
            [500, '{"error":"Internal error"}', RemesitaException::class],
            [200, '{"success":false,"error":"Insufficient funds","errorCode":42}', RemesitaException::class],
            [200, '{"success":false,"code":"KYC_REQUIRED","error":"Verify KYC"}', KycRequiredException::class],
        ];

        foreach ($cases as $case) {
            [$status, $body, $expectedClass] = $case;
            $transport = new MockTransport();
            $transport->push(new HttpResponse($status, [], $body));
            $client = new RemesitaClient(['accessToken' => 'tok', 'transport' => $transport]);

            $caught = null;
            try {
                $client->orders->budget(['sku' => 'TEST', 'recipientAmount' => 10]);
            } catch (\Throwable $e) {
                $caught = $e;
            }
            self::assertInstanceOf($expectedClass, $caught, "Failed asserting $expectedClass for HTTP $status: $body");
        }
    }

    public function testPaymentAuthFeeAssumedByNormalizationAnd203Response(): void
    {
        $transport = new MockTransport();
        // Response uses server typo `feeAassumedBy`
        $transport->push(new HttpResponse(200, [], '{"status":"processing","feeAassumedBy":"collector"}'));
        // HTTP 203 Two-factor choice required must be treated as valid 2xx
        $transport->push(new HttpResponse(203, [], '{"status":"2fa_required","options":["sms","email"],"paymentSession":"ps_1"}'));

        $client = new RemesitaClient(['accessToken' => 'tok', 'transport' => $transport]);

        $res1 = $client->paymentAuth->initiate([
            'businessUnitId' => 'bu_1',
            'concept' => 'Order #1',
            'account' => 'RM111',
            'feeAassumedBy' => 'collector',
        ]);
        self::assertSame('collector', $res1['feeAssumedBy']);

        $sentBody = json_decode((string) $transport->requests[0]['body'], true);
        self::assertSame('collector', $sentBody['feeAssumedBy']);
        self::assertArrayNotHasKey('feeAassumedBy', $sentBody);

        $res2 = $client->paymentAuth->initiate([
            'businessUnitId' => 'bu_1',
            'concept' => 'Order #2',
            'account' => 'RM111',
        ]);
        self::assertSame('2fa_required', $res2['status']);
        self::assertSame('ps_1', $res2['paymentSession']);
    }

    public function testWalletTransferTotpHeaders(): void
    {
        $transport = new MockTransport();
        $transport->push(new HttpResponse(200, [], '{"tid":"tx_99","status":"completed"}'));

        $client = new RemesitaClient(['accessToken' => 'tok', 'transport' => $transport]);
        $res = $client->wallet->transfer(
            'usr_dest',
            ['amount' => 50, 'memo' => 'Lunch'],
            [
                'x-totp-code' => '123456',
                'x-totp-seed' => 'seed_abc',
                'x-transfer-autorization-code' => 'auth_xyz',
            ]
        );

        self::assertSame('tx_99', $res['tid']);
        $reqHeaders = $transport->requests[0]['headers'];
        self::assertSame('123456', $reqHeaders['x-totp-code']);
        self::assertSame('seed_abc', $reqHeaders['x-totp-seed']);
        self::assertSame('auth_xyz', $reqHeaders['x-transfer-autorization-code']);
    }

    public function testAll24OperationsMatchContractVectors(): void
    {
        $vectors = $this->loadVectors();
        $transport = new MockTransport();
        $client = new RemesitaClient([
            'baseUrl' => 'https://api.remesita.com/',
            'apiKey' => 'key_1',
            'apiSecret' => 'sec_1',
            'accessToken' => 'tok_1',
            'transport' => $transport,
        ]);

        // 1. auth
        $client->auth->authenticate();
        // 2-7. account
        $client->account->me();
        $client->account->updateProfile(['name' => 'Jane']);
        $client->account->listBusinesses();
        $client->account->lookupCode('REF123');
        $client->account->balance();
        $client->account->limits('en');
        // 8-10. paymentLinks
        $client->paymentLinks->create(['concept' => 'Test', 'amount' => 10]);
        $client->paymentLinks->list('bu_1', 2, 10);
        $client->paymentLinks->delete('bu_1', 'lnk_1');
        // 11-14. paymentAuth
        $client->paymentAuth->initiate(['businessUnitId' => 'bu_1', 'concept' => 'Pay', 'account' => 'acc_1']);
        $client->paymentAuth->initAuthorization(['businessUnitId' => 'bu_1', 'account' => 'acc_1']);
        $client->paymentAuth->requestCode(['paymentSession' => 'ps_1', 'channel' => 'sms']);
        $client->paymentAuth->validateCode(['paymentSession' => 'ps_1', 'paymentAuthorizationToken' => 'pat_1', 'code' => '000000']);
        // 15-19. orders
        $client->orders->create([
            'businessUnitId' => 'bu_1',
            'sku' => 'SKU1',
            'recipientAmount' => 25,
            'recipientAccount' => 'acc',
            'recipientName' => 'Bob',
            'recipientPhone' => '+15551234',
        ]);
        $client->orders->get('ORD-123');
        $client->orders->budget(['sku' => 'SKU1', 'recipientAmount' => 25]);
        $client->orders->listP2p(['pg' => 1, 'pgSize' => 20]);
        $client->orders->deliveryZones('CU', ['currency' => 'USD']);
        // 20-24. wallet
        $client->wallet->get();
        $client->wallet->transactions(1, 25, ['currency' => 'USD']);
        $client->wallet->exportTransactions(['format' => 'csv']);
        $client->wallet->transfer('uid_1', ['amount' => 10]);
        $client->wallet->cancelTransfer('tid_1');

        self::assertCount(24, $transport->requests);

        $expectedEndpoints = $vectors['endpoints'];
        self::assertCount(24, $expectedEndpoints);

        foreach ($expectedEndpoints as $idx => $ep) {
            $req = $transport->requests[$idx];
            $expectedPath = preg_replace('/\{[^}]+\}/', '[^/?]+', $ep['path']);
            $actualUrlPath = (string) parse_url($req['url'], PHP_URL_PATH);

            self::assertSame($ep['method'], $req['method'], "Mismatch HTTP method at index $idx ({$ep['path']})");
            self::assertTrue(
                preg_match('#^' . $expectedPath . '$#', $actualUrlPath) === 1,
                "Mismatch path at index $idx: expected {$ep['path']}, got $actualUrlPath"
            );
        }

        // Verify query params & public endpoint behavior
        self::assertStringContainsString('locale=en', $transport->requests[6]['url']);
        self::assertStringContainsString('pg=2&pgSize=10', $transport->requests[8]['url']);
        self::assertStringContainsString('currency=USD', $transport->requests[18]['url']);
        self::assertStringContainsString('currency=USD', $transport->requests[20]['url']);

        // Verify deliveryZones works with zero auth credentials
        $unauthTransport = new MockTransport();
        $unauthClient = new RemesitaClient(['transport' => $unauthTransport]);
        $unauthClient->orders->deliveryZones('CU');
        self::assertArrayNotHasKey('Authorization', $unauthTransport->requests[0]['headers']);
    }

    public function testCalculateMerchantAmount(): void
    {
        self::assertSame(100.0, RemesitaClient::calculateMerchantAmount(100.0, []));
        self::assertSame(
            65.0,
            RemesitaClient::calculateMerchantAmount(100.0, [
                ['account' => 'acc_1', 'fixed_amount' => 10],
                ['account' => 'acc_2', 'percentage_amount' => 25],
            ])
        );
        self::assertSame(
            66.67,
            RemesitaClient::calculateMerchantAmount(100.0, [
                ['account' => 'acc_1', 'percentage_amount' => 33.33],
            ])
        );
        self::assertSame(
            0.0,
            RemesitaClient::calculateMerchantAmount(50.0, [
                ['account' => 'acc_1', 'fixed_amount' => 60],
            ])
        );
    }

    public function testWebhookHmacVerificationAndSigningAgainstVectors(): void
    {
        $vectors = $this->loadVectors();
        $hmac = $vectors['webhook_hmac'];

        $secret = $hmac['secret'];
        $ts = (int) $hmac['timestamp'];
        $payload = $hmac['payload'];

        // Signing
        self::assertSame($hmac['rawHex'], WebhookVerifier::signPayload($payload, $secret));
        self::assertSame($hmac['expectedHeader'], WebhookVerifier::signPayload($payload, $secret, $ts));

        // Verification: timestamped header
        self::assertTrue(WebhookVerifier::verifySignature($payload, $hmac['expectedHeader'], $secret, 300, $ts + 10));
        // Verification: expired timestamp
        self::assertFalse(WebhookVerifier::verifySignature($payload, $hmac['expectedHeader'], $secret, 300, $ts + 301));
        // Verification: tolerance bypassed when <= 0
        self::assertTrue(WebhookVerifier::verifySignature($payload, $hmac['expectedHeader'], $secret, 0, $ts + 99999));
        // Verification: raw hex header
        self::assertTrue(WebhookVerifier::verifySignature($payload, $hmac['rawHex'], $secret));
        // Verification: tampered payload / wrong secret / malformed header
        self::assertFalse(WebhookVerifier::verifySignature($payload . ' ', $hmac['expectedHeader'], $secret, 300, $ts));
        self::assertFalse(WebhookVerifier::verifySignature($payload, $hmac['expectedHeader'], 'wrong_secret', 300, $ts));
        self::assertFalse(WebhookVerifier::verifySignature($payload, 't=abc,v1=deadbeef', $secret, 300, $ts));
        self::assertFalse(WebhookVerifier::verifySignature($payload, '', $secret));
    }
}
