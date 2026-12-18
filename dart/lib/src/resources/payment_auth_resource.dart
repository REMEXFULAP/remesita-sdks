import '../http_client.dart';
import '../models.dart';

/// Direct payment capture, quotation, and reusable payer 2FA authorization flow.
class PaymentAuthResource {
  final RemesitaHttpClient _http;

  const PaymentAuthResource(this._http);

  /// `POST /rest/v1/payment/initiate` — Initiate direct payment capture or quotation.
  ///
  /// Normalizes `feeAssumedBy` from `feeAssumedBy ?? feeAassumedBy`.
  Future<PaymentInitiateResult> initiate({
    required String businessUnitId,
    required String concept,
    required String account,
    double? amount,
    String? feeAssumedBy,
    String? paymentAuthorizationToken,
    String? customId,
    String? ipnUrl,
    String? intent,
    List<DistributionItem>? distribution,
    SubscriptionConfig? subscription,
  }) async {
    final body = <String, dynamic>{
      'businessUnitId': businessUnitId,
      'concept': concept,
      'account': account,
      if (amount != null) 'amount': amount,
      if (feeAssumedBy != null) 'feeAssumedBy': feeAssumedBy,
      if (paymentAuthorizationToken != null) 'paymentAuthorizationToken': paymentAuthorizationToken,
      if (customId != null) 'customId': customId,
      if (ipnUrl != null) 'ipnUrl': ipnUrl,
      if (intent != null) 'intent': intent,
      if (distribution != null) 'distribution': distribution.map((d) => d.toJson()).toList(),
      if (subscription != null) 'subscription': subscription.toJson(),
    };
    final res = await _http.request('POST', '/rest/v1/payment/initiate', body: body);
    return PaymentInitiateResult.fromJson(_asMap(res));
  }

  /// `POST /rest/v1/payment/authorization/init` — Start reusable payer payment authorization flow.
  Future<Map<String, dynamic>> initAuthorization({
    required String businessUnitId,
    required String account,
    String? feeAssumedBy,
    List<DistributionItem>? distribution,
    SubscriptionConfig? subscription,
  }) async {
    final body = <String, dynamic>{
      'businessUnitId': businessUnitId,
      'account': account,
      if (feeAssumedBy != null) 'feeAssumedBy': feeAssumedBy,
      if (distribution != null) 'distribution': distribution.map((d) => d.toJson()).toList(),
      if (subscription != null) 'subscription': subscription.toJson(),
    };
    final res = await _http.request('POST', '/rest/v1/payment/authorization/init', body: body);
    return _asMap(res);
  }

  /// `POST /rest/v1/payment/authorization/request` — Dispatch a 2FA code to selected channel.
  Future<Map<String, dynamic>> requestCode({
    required String paymentSession,
    required String channel,
  }) async {
    final body = <String, dynamic>{
      'paymentSession': paymentSession,
      'channel': channel,
    };
    final res = await _http.request('POST', '/rest/v1/payment/authorization/request', body: body);
    return _asMap(res);
  }

  /// `POST /rest/v1/payment/authorization/validate` — Validate payer 2FA code.
  Future<Map<String, dynamic>> validateCode({
    required String paymentSession,
    required String paymentAuthorizationToken,
    required String code,
    String? recipientAccount,
  }) async {
    final body = <String, dynamic>{
      'paymentSession': paymentSession,
      'paymentAuthorizationToken': paymentAuthorizationToken,
      'code': code,
      if (recipientAccount != null) 'recipientAccount': recipientAccount,
    };
    final res = await _http.request('POST', '/rest/v1/payment/authorization/validate', body: body);
    return _asMap(res);
  }
}

Map<String, dynamic> _asMap(dynamic value) {
  if (value is Map<String, dynamic>) return value;
  return <String, dynamic>{'data': value};
}
