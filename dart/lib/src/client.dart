import 'http_client.dart';
import 'pricing.dart' as pricing;
import 'resources/account_resource.dart';
import 'resources/auth_resource.dart';
import 'resources/orders_resource.dart';
import 'resources/payment_auth_resource.dart';
import 'resources/payment_links_resource.dart';
import 'resources/wallet_resource.dart';

/// Configuration options for [RemesitaClient].
class RemesitaConfig {
  final String baseUrl;
  final String? apiKey;
  final String? apiSecret;
  final String? accessToken;
  final Duration timeout;
  final int maxRetries;
  final RemesitaTransport? transport;
  final RemesitaSleeper? sleeper;

  const RemesitaConfig({
    this.baseUrl = RemesitaHttpClient.defaultBaseUrl,
    this.apiKey,
    this.apiSecret,
    this.accessToken,
    this.timeout = const Duration(seconds: 30),
    this.maxRetries = 3,
    this.transport,
    this.sleeper,
  });
}

/// Official Remesita REST API client.
class RemesitaClient {
  final RemesitaHttpClient _http;

  late final AuthResource auth;
  late final AccountResource account;
  late final PaymentLinksResource paymentLinks;
  late final PaymentAuthResource paymentAuth;
  late final OrdersResource orders;
  late final WalletResource wallet;

  RemesitaClient({
    String? baseUrl,
    String? apiKey,
    String? apiSecret,
    String? accessToken,
    Duration timeout = const Duration(seconds: 30),
    int maxRetries = 3,
    RemesitaTransport? transport,
    RemesitaSleeper? sleeper,
  }) : _http = RemesitaHttpClient(
          baseUrl: baseUrl,
          apiKey: apiKey,
          apiSecret: apiSecret,
          accessToken: accessToken,
          timeout: timeout,
          maxRetries: maxRetries,
          transport: transport,
          sleeper: sleeper,
        ) {
    auth = AuthResource(_http);
    account = AccountResource(_http);
    paymentLinks = PaymentLinksResource(_http);
    paymentAuth = PaymentAuthResource(_http);
    orders = OrdersResource(_http);
    wallet = WalletResource(_http);
  }

  /// Creates a [RemesitaClient] from a [RemesitaConfig] instance.
  factory RemesitaClient.fromConfig(RemesitaConfig config) => RemesitaClient(
        baseUrl: config.baseUrl,
        apiKey: config.apiKey,
        apiSecret: config.apiSecret,
        accessToken: config.accessToken,
        timeout: config.timeout,
        maxRetries: config.maxRetries,
        transport: config.transport,
        sleeper: config.sleeper,
      );

  /// Normalized base URL (trailing slash stripped).
  String get baseUrl => _http.baseUrl;

  /// Current normalized access token (never prefixed with `Bearer `).
  String? get accessToken => _http.accessToken;

  /// Sets and normalizes the access token.
  void setAccessToken(String? token) => _http.setAccessToken(token);

  /// Computes local merchant charge amount, fee, and payer total.
  pricing.MerchantAmountCalculation calculateMerchantAmount({
    required double desiredNetAmount,
    double fixFee = 0.0,
    double percentFee = 0.0,
    String feeAssumedBy = 'collector',
  }) =>
      pricing.calculateMerchantAmount(
        desiredNetAmount: desiredNetAmount,
        fixFee: fixFee,
        percentFee: percentFee,
        feeAssumedBy: feeAssumedBy,
      );

  /// Closes the underlying HTTP transport.
  void close() => _http.close();
}
