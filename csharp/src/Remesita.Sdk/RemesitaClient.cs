using Remesita.Sdk.Http;
using Remesita.Sdk.Models;
using Remesita.Sdk.Resources;

namespace Remesita.Sdk;

/// <summary>
/// Official Remesita REST API client for .NET 8+.
/// </summary>
public sealed class RemesitaClient : IDisposable
{
    private readonly RemesitaHttpClient _http;

    public AuthResource Auth { get; }
    public AccountResource Account { get; }
    public PaymentLinksResource PaymentLinks { get; }
    public PaymentAuthResource PaymentAuth { get; }
    public OrdersResource Orders { get; }
    public WalletResource Wallet { get; }

    public RemesitaClient(RemesitaOptions? options = null)
    {
        _http = new RemesitaHttpClient(options ?? new RemesitaOptions());
        Auth = new AuthResource(_http);
        Account = new AccountResource(_http);
        PaymentLinks = new PaymentLinksResource(_http);
        PaymentAuth = new PaymentAuthResource(_http);
        Orders = new OrdersResource(_http);
        Wallet = new WalletResource(_http);
    }

    public RemesitaClient(
        string apiKey,
        string apiSecret,
        string baseUrl = RemesitaOptions.DefaultBaseUrl)
        : this(new RemesitaOptions
        {
            ApiKey = apiKey,
            ApiSecret = apiSecret,
            BaseUrl = baseUrl,
        })
    {
    }

    public string BaseUrl => _http.BaseUrl;

    public string? AccessToken => _http.AccessToken;

    public void SetAccessToken(string? token) => _http.SetAccessToken(token);

    /// <summary>
    /// Computes the merchant charge amount, fee, and payer total locally using
    /// the Remesita gateway fee formula (<c>fee = fixFee + amount * percentFee</c>).
    /// </summary>
    public static MerchantAmountCalculation CalculateMerchantAmount(
        decimal desiredNetAmount,
        decimal fixFee = 0m,
        decimal percentFee = 0m,
        string feeAssumedBy = "collector")
    {
        if (desiredNetAmount <= 0m)
        {
            throw new ArgumentOutOfRangeException(nameof(desiredNetAmount), "Must be greater than zero.");
        }
        if (fixFee < 0m)
        {
            throw new ArgumentOutOfRangeException(nameof(fixFee), "Must be non-negative.");
        }
        if (percentFee < 0m || percentFee >= 1m)
        {
            throw new ArgumentOutOfRangeException(nameof(percentFee), "Must be a decimal fraction in [0, 1).");
        }

        var normalizedBearer = string.Equals(feeAssumedBy?.Trim(), "payer", StringComparison.OrdinalIgnoreCase)
            ? "payer"
            : "collector";

        if (normalizedBearer == "payer")
        {
            var fee = Math.Round(fixFee + (desiredNetAmount * percentFee), 2, MidpointRounding.AwayFromZero);
            var net = Math.Round(desiredNetAmount, 2, MidpointRounding.AwayFromZero);
            return new MerchantAmountCalculation
            {
                ChargeAmount = net,
                NetAmount = net,
                PayerTotal = Math.Round(net + fee, 2, MidpointRounding.AwayFromZero),
                Fee = fee,
                FixFee = fixFee,
                PercentFee = percentFee,
                FeeAssumedBy = normalizedBearer,
            };
        }

        var gross = Math.Round((desiredNetAmount + fixFee) / (1m - percentFee), 2, MidpointRounding.AwayFromZero);
        var netCollector = Math.Round(desiredNetAmount, 2, MidpointRounding.AwayFromZero);
        return new MerchantAmountCalculation
        {
            ChargeAmount = gross,
            NetAmount = netCollector,
            PayerTotal = gross,
            Fee = Math.Round(gross - netCollector, 2, MidpointRounding.AwayFromZero),
            FixFee = fixFee,
            PercentFee = percentFee,
            FeeAssumedBy = normalizedBearer,
        };
    }

    public void Dispose() => _http.Dispose();
}
