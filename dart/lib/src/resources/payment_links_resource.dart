import '../http_client.dart';

/// Hosted checkout payment links resource.
class PaymentLinksResource {
  final RemesitaHttpClient _http;

  const PaymentLinksResource(this._http);

  /// `POST /rest/v1/payment-link` — Create a hosted checkout payment link.
  Future<Map<String, dynamic>> create({
    required String concept,
    String? businessUnitId,
    double? amount,
    String? ipnUrl,
    String? successUrl,
    String? cancelUrl,
    String? customId,
    String? payerName,
    String? payerPhone,
    String? payerEmail,
    String? collectionAccount,
    String? feeAssumedBy,
    List<String>? methods,
    bool? allowTips,
  }) async {
    final body = <String, dynamic>{
      'concept': concept,
      if (businessUnitId != null) 'businessUnitId': businessUnitId,
      if (amount != null) 'amount': amount,
      if (ipnUrl != null) 'ipnUrl': ipnUrl,
      if (successUrl != null) 'successUrl': successUrl,
      if (cancelUrl != null) 'cancelUrl': cancelUrl,
      if (customId != null) 'customId': customId,
      if (payerName != null) 'payerName': payerName,
      if (payerPhone != null) 'payerPhone': payerPhone,
      if (payerEmail != null) 'payerEmail': payerEmail,
      if (collectionAccount != null) 'collectionAccount': collectionAccount,
      if (feeAssumedBy != null) 'feeAssumedBy': feeAssumedBy,
      if (methods != null) 'methods': methods,
      if (allowTips != null) 'allowTips': allowTips,
    };
    final res = await _http.request('POST', '/rest/v1/payment-link', body: body);
    return _asMap(res);
  }

  /// `GET /rest/v1/payment/{businessUnitIdOrWallet}/links` — List owned payment links.
  Future<dynamic> list(
    String businessUnitIdOrWallet, {
    int? pg,
    int? pgSize,
  }) async {
    final encoded = Uri.encodeComponent(businessUnitIdOrWallet);
    return _http.request(
      'GET',
      '/rest/v1/payment/$encoded/links',
      query: <String, dynamic>{
        if (pg != null) 'pg': pg,
        if (pgSize != null) 'pgSize': pgSize,
      },
    );
  }

  /// `DELETE /rest/v1/payment/{businessUnitId}/link/{id}` — Delete an owned payment link.
  Future<Map<String, dynamic>> delete(String businessUnitId, String id) async {
    final encodedBiz = Uri.encodeComponent(businessUnitId);
    final encodedId = Uri.encodeComponent(id);
    final res = await _http.request('DELETE', '/rest/v1/payment/$encodedBiz/link/$encodedId');
    return _asMap(res);
  }
}

Map<String, dynamic> _asMap(dynamic value) {
  if (value is Map<String, dynamic>) return value;
  return <String, dynamic>{'data': value};
}
