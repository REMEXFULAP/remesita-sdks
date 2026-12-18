using System.Net;
using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;
using Remesita.Sdk;
using Remesita.Sdk.Exceptions;
using Remesita.Sdk.Webhooks;
using Xunit;

namespace Remesita.Sdk.Tests;

public sealed class RemesitaClientTests
{
    private sealed record RecordedRequest(
        HttpMethod Method,
        Uri Uri,
        Dictionary<string, string> Headers,
        string? Body);

    private sealed class MockHttpMessageHandler : HttpMessageHandler
    {
        private readonly Func<HttpRequestMessage, int, HttpResponseMessage> _handler;
        public List<RecordedRequest> Requests { get; } = new();

        public MockHttpMessageHandler(Func<HttpRequestMessage, int, HttpResponseMessage> handler)
        {
            _handler = handler;
        }

        protected override async Task<HttpResponseMessage> SendAsync(
            HttpRequestMessage request,
            CancellationToken cancellationToken)
        {
            var body = request.Content is null
                ? null
                : await request.Content.ReadAsStringAsync(cancellationToken).ConfigureAwait(false);

            var headers = new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase);
            foreach (var h in request.Headers)
            {
                headers[h.Key] = string.Join(", ", h.Value);
            }
            if (request.Content is not null)
            {
                foreach (var h in request.Content.Headers)
                {
                    headers[h.Key] = string.Join(", ", h.Value);
                }
            }

            var index = Requests.Count;
            Requests.Add(new RecordedRequest(request.Method, request.RequestUri!, headers, body));
            return _handler(request, index);
        }
    }

    private static HttpResponseMessage JsonResponse(
        object payload,
        HttpStatusCode statusCode = HttpStatusCode.OK,
        Dictionary<string, string>? headers = null)
    {
        var json = payload is JsonNode node
            ? node.ToJsonString()
            : JsonSerializer.Serialize(payload);
        var message = new HttpResponseMessage(statusCode)
        {
            Content = new StringContent(json, Encoding.UTF8, "application/json"),
        };
        if (headers is not null)
        {
            foreach (var kv in headers)
            {
                message.Headers.TryAddWithoutValidation(kv.Key, kv.Value);
            }
        }
        return message;
    }

    private static string FindContractVectorsPath()
    {
        var dir = new DirectoryInfo(AppContext.BaseDirectory);
        while (dir is not null)
        {
            var candidate = Path.Combine(dir.FullName, "spec", "fixtures", "contract-vectors.json");
            if (File.Exists(candidate))
            {
                return candidate;
            }
            dir = dir.Parent;
        }

        var cwdCandidate = Path.GetFullPath(Path.Combine(Directory.GetCurrentDirectory(), "..", "..", "..", "spec", "fixtures", "contract-vectors.json"));
        if (File.Exists(cwdCandidate))
        {
            return cwdCandidate;
        }

        throw new FileNotFoundException("Could not locate spec/fixtures/contract-vectors.json");
    }

    [Fact]
    public void BaseUrl_DefaultsAndStripsTrailingSlashes()
    {
        using var defaultClient = new RemesitaClient(new RemesitaOptions { AccessToken = "tok" });
        Assert.Equal("https://api.remesita.com", defaultClient.BaseUrl);

        using var customClient = new RemesitaClient(new RemesitaOptions
        {
            BaseUrl = "https://sandbox.remesita.com///",
            AccessToken = "tok",
        });
        Assert.Equal("https://sandbox.remesita.com", customClient.BaseUrl);
    }

    [Fact]
    public async Task BearerNormalization_StripsDuplicatePrefixes()
    {
        var handler = new MockHttpMessageHandler((req, _) =>
        {
            if (req.RequestUri!.AbsolutePath == "/rest/v1/auth")
            {
                return JsonResponse(new { accessToken = "Bearer rms_live_abc123", user = new { id = 1 } });
            }
            return JsonResponse(new { id = 1, name = "Demo" });
        });

        using var client = new RemesitaClient(new RemesitaOptions
        {
            ApiKey = "key_1",
            ApiSecret = "sec_1",
            HttpMessageHandler = handler,
        });

        var auth = await client.Auth.AuthenticateAsync();
        Assert.Equal("rms_live_abc123", auth.AccessToken);
        Assert.Equal("rms_live_abc123", client.AccessToken);

        await client.Account.GetProfileAsync();
        Assert.Equal("Bearer rms_live_abc123", handler.Requests[1].Headers["Authorization"]);

        client.SetAccessToken("bearer   Bearer  rms_live_abc123");
        Assert.Equal("rms_live_abc123", client.AccessToken);
    }

    [Fact]
    public async Task LazyAuthAndSingle401RefreshRetry_SucceedsOnceAndThrowsOnSecond401()
    {
        var authCalls = 0;
        var meCalls = 0;
        var handler = new MockHttpMessageHandler((req, _) =>
        {
            if (req.RequestUri!.AbsolutePath == "/rest/v1/auth")
            {
                authCalls++;
                return JsonResponse(new { accessToken = authCalls == 1 ? "Bearer tok_1" : "tok_2" });
            }
            if (req.RequestUri!.AbsolutePath == "/rest/v1/me")
            {
                meCalls++;
                if (meCalls == 1)
                {
                    return JsonResponse(new { error = "Token expired" }, HttpStatusCode.Unauthorized);
                }
                return JsonResponse(new { id = 42, email = "a@b.com" });
            }
            return JsonResponse(new { }, HttpStatusCode.NotFound);
        });

        using var client = new RemesitaClient(new RemesitaOptions
        {
            ApiKey = "k",
            ApiSecret = "s",
            HttpMessageHandler = handler,
        });

        var profile = await client.Account.GetProfileAsync();
        Assert.Equal(42, profile["id"]!.GetValue<int>());
        Assert.Equal(2, authCalls);
        Assert.Equal(2, meCalls);
        Assert.Equal("Bearer tok_2", handler.Requests[^1].Headers["Authorization"]);

        // Now verify second 401 does not loop infinitely
        var failAuthCalls = 0;
        var failHandler = new MockHttpMessageHandler((req, _) =>
        {
            if (req.RequestUri!.AbsolutePath == "/rest/v1/auth")
            {
                failAuthCalls++;
                return JsonResponse(new { accessToken = $"tok_{failAuthCalls}" });
            }
            return JsonResponse(new { error = "Unauthorized" }, HttpStatusCode.Unauthorized);
        });

        using var failClient = new RemesitaClient(new RemesitaOptions
        {
            ApiKey = "k",
            ApiSecret = "s",
            AccessToken = "stale",
            HttpMessageHandler = failHandler,
        });

        var ex = await Assert.ThrowsAsync<AuthenticationException>(() => failClient.Account.GetProfileAsync());
        Assert.Equal(401, ex.StatusCode);
        Assert.Equal(1, failAuthCalls);
    }

    [Fact]
    public async Task RateLimit429_HonorsRetryAfterAndThrowsWhenExhausted()
    {
        var sleeps = new List<TimeSpan>();
        var attempt = 0;
        var handler = new MockHttpMessageHandler((_, _) =>
        {
            attempt++;
            if (attempt <= 2)
            {
                return JsonResponse(
                    new { error = "Rate limit" },
                    HttpStatusCode.TooManyRequests,
                    new Dictionary<string, string> { ["Retry-After"] = "2" });
            }
            return JsonResponse(new { usd = 150 });
        });

        using var client = new RemesitaClient(new RemesitaOptions
        {
            AccessToken = "tok",
            MaxRetries = 2,
            HttpMessageHandler = handler,
            Sleeper = (d, _) =>
            {
                sleeps.Add(d);
                return Task.CompletedTask;
            },
        });

        var balance = await client.Account.GetBalanceAsync();
        Assert.Equal(150, balance["usd"]!.GetValue<int>());
        Assert.Equal(2, sleeps.Count);
        Assert.All(sleeps, d => Assert.Equal(TimeSpan.FromSeconds(2), d));

        var exhaustHandler = new MockHttpMessageHandler((_, _) => JsonResponse(
            new { error = "Quota exceeded", code = "RATE_LIMIT" },
            HttpStatusCode.TooManyRequests,
            new Dictionary<string, string> { ["Retry-After"] = "5" }));

        using var exhaustClient = new RemesitaClient(new RemesitaOptions
        {
            AccessToken = "tok",
            MaxRetries = 1,
            HttpMessageHandler = exhaustHandler,
            Sleeper = (_, _) => Task.CompletedTask,
        });

        var ex = await Assert.ThrowsAsync<RateLimitException>(() => exhaustClient.Account.GetBalanceAsync());
        Assert.Equal(429, ex.StatusCode);
        Assert.Equal(TimeSpan.FromSeconds(5), ex.RetryAfter);
        Assert.Equal(5, ex.RetryAfterSeconds);
        Assert.Equal(2, exhaustHandler.Requests.Count);
    }

    [Fact]
    public async Task TypedErrorHierarchyAndSoft200_MapAllExpectedExceptions()
    {
        var cases = new (HttpStatusCode Status, object Body, Type ExpectedType)[]
        {
            (HttpStatusCode.BadRequest, new { error = "Bad input" }, typeof(ValidationException)),
            ((HttpStatusCode)422, new { error = "Invalid field", field = "sku" }, typeof(ValidationException)),
            (HttpStatusCode.Unauthorized, new { error = "Unauthorized" }, typeof(AuthenticationException)),
            (HttpStatusCode.Forbidden, new { error = "Forbidden" }, typeof(PermissionException)),
            (HttpStatusCode.Forbidden, new { error = "KYC required", code = "KYC_REQUIRED" }, typeof(KycRequiredException)),
            (HttpStatusCode.NotFound, new { error = "Not found" }, typeof(NotFoundException)),
            ((HttpStatusCode)511, new { error = "TOTP required" }, typeof(TotpRequiredException)),
            (HttpStatusCode.OK, new { success = false, code = "KYC_REQUIRED", errorCode = 403, error = "Verify KYC" }, typeof(KycRequiredException)),
            (HttpStatusCode.OK, new { success = false, error = "Soft failure" }, typeof(RemesitaException)),
        };

        foreach (var (status, body, expectedType) in cases)
        {
            var handler = new MockHttpMessageHandler((_, _) => JsonResponse(body, status));
            using var client = new RemesitaClient(new RemesitaOptions
            {
                AccessToken = "tok",
                HttpMessageHandler = handler,
            });

            var ex = await Assert.ThrowsAnyAsync<RemesitaException>(() => client.Account.GetProfileAsync());
            Assert.Equal(expectedType, ex.GetType());
        }
    }

    [Fact]
    public async Task PaymentAuthInitiate_NormalizesFeeAssumedByFromLegacyTypo()
    {
        var handler = new MockHttpMessageHandler((_, idx) =>
        {
            if (idx == 0)
            {
                return JsonResponse(new
                {
                    status = "processing",
                    order = "RM999",
                    feeAassumedBy = "collector",
                    fee = 2.5m,
                    totalAmount = 50.0m,
                });
            }
            return JsonResponse(new
            {
                status = "processing",
                order = "RM1000",
                feeAssumedBy = "payer",
                feeAassumedBy = "collector",
            });
        });

        using var client = new RemesitaClient(new RemesitaOptions
        {
            AccessToken = "tok",
            HttpMessageHandler = handler,
        });

        var r1 = await client.PaymentAuth.InitiateAsync("biz_1", "Order 1", "W123", amount: 50m);
        Assert.Equal("collector", r1.FeeAssumedBy);
        Assert.Equal("collector", r1.Raw["feeAssumedBy"]?.ToString());

        var r2 = await client.PaymentAuth.InitiateAsync("biz_1", "Order 2", "W123", amount: 50m);
        Assert.Equal("payer", r2.FeeAssumedBy);
    }

    [Fact]
    public void CalculateMerchantAmount_ComputesCollectorGrossUpAndPayerPassThrough()
    {
        var collector = RemesitaClient.CalculateMerchantAmount(100m, fixFee: 1m, percentFee: 0.05m, feeAssumedBy: "collector");
        Assert.Equal(106.32m, collector.ChargeAmount);
        Assert.Equal(100m, collector.NetAmount);
        Assert.Equal(6.32m, collector.Fee);
        Assert.Equal(106.32m, collector.PayerTotal);

        var payer = RemesitaClient.CalculateMerchantAmount(100m, fixFee: 1m, percentFee: 0.05m, feeAssumedBy: "payer");
        Assert.Equal(100m, payer.ChargeAmount);
        Assert.Equal(100m, payer.NetAmount);
        Assert.Equal(6.00m, payer.Fee);
        Assert.Equal(106.00m, payer.PayerTotal);
    }

    [Fact]
    public void WebhookVerifier_MatchesContractVectors()
    {
        var path = FindContractVectorsPath();
        var root = JsonNode.Parse(File.ReadAllText(path))!.AsObject();
        var hmac = root["webhook_hmac"]!.AsObject();

        var secret = hmac["secret"]!.GetValue<string>();
        var timestamp = hmac["timestamp"]!.GetValue<long>();
        var payload = hmac["payload"]!.GetValue<string>();
        var rawHex = hmac["rawHex"]!.GetValue<string>();
        var stampedHex = hmac["stampedHex"]!.GetValue<string>();
        var expectedHeader = hmac["expectedHeader"]!.GetValue<string>();

        Assert.Equal(rawHex, WebhookVerifier.SignPayload(payload, secret, raw: true));
        Assert.Equal(expectedHeader, WebhookVerifier.SignPayload(payload, secret, timestamp: timestamp));
        Assert.Contains(stampedHex, expectedHeader, StringComparison.Ordinal);

        Assert.True(WebhookVerifier.VerifySignature(payload, expectedHeader, secret, toleranceSeconds: 300, nowTimestamp: timestamp + 60));
        Assert.False(WebhookVerifier.VerifySignature(payload, expectedHeader, secret, toleranceSeconds: 300, nowTimestamp: timestamp + 301));
        Assert.True(WebhookVerifier.VerifySignature(payload, rawHex, secret));
        Assert.False(WebhookVerifier.VerifySignature(payload + " ", expectedHeader, secret, nowTimestamp: timestamp));
        Assert.False(WebhookVerifier.VerifySignature(payload, expectedHeader, "wrong_secret", nowTimestamp: timestamp));
    }

    [Fact]
    public async Task All24Operations_EmitExpectedHttpMethodsPathsAndHeaders()
    {
        var handler = new MockHttpMessageHandler((req, _) =>
        {
            var path = req.RequestUri!.AbsolutePath;
            return path switch
            {
                "/rest/v1/auth" => JsonResponse(new { accessToken = "tok_all" }),
                "/rest/v1/business" => JsonResponse(new[] { new { id = "biz_1", name = "Demo" } }),
                "/rest/v1/payment/initiate" => JsonResponse(new { status = "approved", feeAssumedBy = "payer" }),
                "/rest/v1/payment/authorization/init" => JsonResponse(new { status = "2fa_required", paymentSession = "ps_1" }, (HttpStatusCode)203),
                "/rest/v1/operation/delivery-zone/CU" => JsonResponse(new[] { new { city = "Havana" } }),
                _ => JsonResponse(new { ok = true }),
            };
        });

        using var client = new RemesitaClient(new RemesitaOptions
        {
            ApiKey = "k1",
            ApiSecret = "s1",
            HttpMessageHandler = handler,
        });

        // 1. Auth
        await client.Auth.AuthenticateAsync();
        // 2-7. Account
        await client.Account.GetProfileAsync();
        await client.Account.UpdateProfileAsync(name: "Jane", gender: "F", countryIso: "US", phone: "+15550001111");
        var businesses = await client.Account.ListBusinessesAsync();
        Assert.Single(businesses);
        await client.Account.LookupByCodeAsync("REF 123");
        await client.Account.GetBalanceAsync();
        await client.Account.GetLimitsAsync(locale: "en");
        // 8-10. PaymentLinks
        await client.PaymentLinks.CreateAsync("Invoice", businessUnitId: "biz_1", amount: 25m, feeAssumedBy: "payer");
        await client.PaymentLinks.ListAsync("biz_1", pg: 2, pgSize: 10);
        await client.PaymentLinks.DeleteAsync("biz_1", "link_9");
        // 11-14. PaymentAuth
        await client.PaymentAuth.InitiateAsync("biz_1", "Charge", "W1", amount: 10m);
        await client.PaymentAuth.InitAuthorizationAsync("biz_1", "W1");
        await client.PaymentAuth.RequestCodeAsync("ps_1", "telegram");
        await client.PaymentAuth.ValidateCodeAsync("ps_1", "pat_1", "123456");
        // 15-19. Orders
        await client.Orders.CreateAsync("biz_1", "REMIT", 50m, "ACC1", "John", "+5355500011");
        await client.Orders.GetAsync("RM123");
        await client.Orders.QuoteAsync("REMIT", 50m, businessUnitId: "biz_1");
        await client.Orders.ListP2pAsync(pg: 1, pgSize: 20, start: "2026-01-01", end: "2026-01-31");
        await client.Orders.GetDeliveryZonesAsync("CU", currency: "USD", sku: "CASH");
        // 20-24. Wallet
        await client.Wallet.GetSummaryAsync();
        await client.Wallet.ListTransactionsAsync(pg: 2, pgSize: 15, currency: "USD", q: "coffee");
        await client.Wallet.ExportTransactionsAsync(format: "csv", email: "ops@example.com");
        await client.Wallet.TransferAsync(
            "usr_9",
            amount: 12.5m,
            memo: "Lunch",
            speed: "express",
            totpCode: "654321",
            totpSeed: "seed_abc",
            transferAuthorizationCode: "tac_xyz");
        await client.Wallet.CancelTransferAsync("tx_77");

        var expected = new (HttpMethod Method, string Path)[]
        {
            (HttpMethod.Post, "/rest/v1/auth"),
            (HttpMethod.Get, "/rest/v1/me"),
            (HttpMethod.Patch, "/rest/v1/me"),
            (HttpMethod.Get, "/rest/v1/business"),
            (HttpMethod.Get, "/rest/v1/user/lookup-code/REF%20123"),
            (HttpMethod.Get, "/rest/v1/balance"),
            (HttpMethod.Get, "/rest/v1/limits"),
            (HttpMethod.Post, "/rest/v1/payment-link"),
            (HttpMethod.Get, "/rest/v1/payment/biz_1/links"),
            (HttpMethod.Delete, "/rest/v1/payment/biz_1/link/link_9"),
            (HttpMethod.Post, "/rest/v1/payment/initiate"),
            (HttpMethod.Post, "/rest/v1/payment/authorization/init"),
            (HttpMethod.Post, "/rest/v1/payment/authorization/request"),
            (HttpMethod.Post, "/rest/v1/payment/authorization/validate"),
            (HttpMethod.Put, "/rest/v1/operation/order"),
            (HttpMethod.Get, "/rest/v1/operation/order/RM123"),
            (HttpMethod.Post, "/rest/v1/operation/budget"),
            (HttpMethod.Get, "/rest/v1/operation/p2p"),
            (HttpMethod.Get, "/rest/v1/operation/delivery-zone/CU"),
            (HttpMethod.Get, "/rest/v1/wallet"),
            (HttpMethod.Get, "/rest/v1/wallet/transactions/2/15"),
            (HttpMethod.Post, "/rest/v1/wallet/transactions/export"),
            (HttpMethod.Post, "/rest/v1/wallet/transfer/usr_9"),
            (HttpMethod.Delete, "/rest/v1/wallet/transfer/tx_77/cancel"),
        };

        Assert.Equal(24, handler.Requests.Count);
        for (var i = 0; i < expected.Length; i++)
        {
            Assert.Equal(expected[i].Method, handler.Requests[i].Method);
            Assert.Equal(expected[i].Path, handler.Requests[i].Uri.AbsolutePath);
        }

        // Public delivery-zone request skips Authorization header and forwards query params
        Assert.False(handler.Requests[18].Headers.ContainsKey("Authorization"));
        Assert.Contains("currency=USD", handler.Requests[18].Uri.Query, StringComparison.Ordinal);
        Assert.Contains("sku=CASH", handler.Requests[18].Uri.Query, StringComparison.Ordinal);

        // Wallet transfer emits TOTP headers
        var transferReq = handler.Requests[22];
        Assert.Equal("654321", transferReq.Headers["x-totp-code"]);
        Assert.Equal("seed_abc", transferReq.Headers["x-totp-seed"]);
        Assert.Equal("tac_xyz", transferReq.Headers["x-transfer-autorization-code"]);
    }
}
