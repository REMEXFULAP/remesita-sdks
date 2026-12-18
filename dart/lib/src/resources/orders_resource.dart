import '../http_client.dart';

/// Disbursement / service orders, quotations, P2P operations, and delivery zones.
class OrdersResource {
  final RemesitaHttpClient _http;

  const OrdersResource(this._http);

  /// `PUT /rest/v1/operation/order` — Create and enqueue a disbursement or service order.
  Future<Map<String, dynamic>> create({
    required String businessUnitId,
    required String sku,
    required double recipientAmount,
    required String recipientAccount,
    required String recipientName,
    required String recipientPhone,
    String? recipientIdNumber,
    String? recipientEmail,
    String? recipientIso,
    String? recipientRelationship,
    String? reference,
    String? paymentMethod,
    String? senderName,
    String? senderPhone,
    String? senderEmail,
    String? speed,
    String? packageId,
  }) async {
    final body = <String, dynamic>{
      'businessUnitId': businessUnitId,
      'sku': sku,
      'recipientAmount': recipientAmount,
      'recipientAccount': recipientAccount,
      'recipientName': recipientName,
      'recipientPhone': recipientPhone,
      if (recipientIdNumber != null) 'recipientIdNumber': recipientIdNumber,
      if (recipientEmail != null) 'recipientEmail': recipientEmail,
      if (recipientIso != null) 'recipientIso': recipientIso,
      if (recipientRelationship != null) 'recipientRelationship': recipientRelationship,
      if (reference != null) 'reference': reference,
      if (paymentMethod != null) 'paymentMethod': paymentMethod,
      if (senderName != null) 'senderName': senderName,
      if (senderPhone != null) 'senderPhone': senderPhone,
      if (senderEmail != null) 'senderEmail': senderEmail,
      if (speed != null) 'speed': speed,
      if (packageId != null) 'packageId': packageId,
    };
    final res = await _http.request('PUT', '/rest/v1/operation/order', body: body);
    return _asMap(res);
  }

  /// `GET /rest/v1/operation/order/{reference}` — Get order status and details.
  Future<Map<String, dynamic>> get(String reference) async {
    final encoded = Uri.encodeComponent(reference);
    final res = await _http.request('GET', '/rest/v1/operation/order/$encoded');
    return _asMap(res);
  }

  /// `POST /rest/v1/operation/budget` — Calculate a live quotation/budget for a service SKU.
  Future<Map<String, dynamic>> quote({
    required String sku,
    required double recipientAmount,
    String? businessUnitId,
    String? paymentMethod,
    String? recipientIso,
  }) async {
    final body = <String, dynamic>{
      'sku': sku,
      'recipientAmount': recipientAmount,
      if (businessUnitId != null) 'businessUnitId': businessUnitId,
      if (paymentMethod != null) 'paymentMethod': paymentMethod,
      if (recipientIso != null) 'recipientIso': recipientIso,
    };
    final res = await _http.request('POST', '/rest/v1/operation/budget', body: body);
    return _asMap(res);
  }

  /// Alias for [quote] matching the `/operation/budget` path name.
  Future<Map<String, dynamic>> budget({
    required String sku,
    required double recipientAmount,
    String? businessUnitId,
    String? paymentMethod,
    String? recipientIso,
  }) =>
      quote(
        sku: sku,
        recipientAmount: recipientAmount,
        businessUnitId: businessUnitId,
        paymentMethod: paymentMethod,
        recipientIso: recipientIso,
      );

  /// `GET /rest/v1/operation/p2p` — List paginated P2P operations.
  Future<Map<String, dynamic>> listP2p({
    int? pg,
    int? pgSize,
    String? start,
    String? end,
  }) async {
    final res = await _http.request(
      'GET',
      '/rest/v1/operation/p2p',
      query: <String, dynamic>{
        if (pg != null) 'pg': pg,
        if (pgSize != null) 'pgSize': pgSize,
        if (start != null) 'start': start,
        if (end != null) 'end': end,
      },
    );
    return _asMap(res);
  }

  /// `GET /rest/v1/operation/delivery-zone/{iso2}` — List cash delivery zones (public).
  Future<dynamic> getDeliveryZones(
    String iso2, {
    String? currency,
    String? sku,
  }) async {
    final encoded = Uri.encodeComponent(iso2);
    return _http.request(
      'GET',
      '/rest/v1/operation/delivery-zone/$encoded',
      query: <String, dynamic>{
        if (currency != null) 'currency': currency,
        if (sku != null) 'sku': sku,
      },
      requiresAuth: false,
    );
  }
}

Map<String, dynamic> _asMap(dynamic value) {
  if (value is Map<String, dynamic>) return value;
  return <String, dynamic>{'data': value};
}
