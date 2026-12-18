import '../http_client.dart';

/// Wallet summary, transactions, export, P2P/C2C transfer, and cancellation.
class WalletResource {
  final RemesitaHttpClient _http;

  const WalletResource(this._http);

  /// `GET /rest/v1/wallet` — Get wallet address, balances, quota, and recent transactions.
  Future<Map<String, dynamic>> getSummary() async {
    final res = await _http.request('GET', '/rest/v1/wallet');
    return _asMap(res);
  }

  /// `GET /rest/v1/wallet/transactions/{pg}/{pgSize}` — List paginated wallet transactions.
  Future<Map<String, dynamic>> listTransactions({
    int pg = 1,
    int pgSize = 25,
    int? walletId,
    String? balanceType,
    String? currency,
    String? q,
    String? from,
    String? to,
  }) async {
    final res = await _http.request(
      'GET',
      '/rest/v1/wallet/transactions/$pg/$pgSize',
      query: <String, dynamic>{
        if (walletId != null) 'walletId': walletId,
        if (balanceType != null) 'balanceType': balanceType,
        if (currency != null) 'currency': currency,
        if (q != null) 'q': q,
        if (from != null) 'from': from,
        if (to != null) 'to': to,
      },
    );
    return _asMap(res);
  }

  /// `POST /rest/v1/wallet/transactions/export` — Trigger wallet transactions export via email.
  Future<Map<String, dynamic>> exportTransactions({
    String? format,
    String? email,
    String? balanceType,
    String? currency,
    String? q,
  }) async {
    final body = <String, dynamic>{
      if (format != null) 'format': format,
      if (email != null) 'email': email,
      if (balanceType != null) 'balanceType': balanceType,
      if (currency != null) 'currency': currency,
      if (q != null) 'q': q,
    };
    final res = await _http.request(
      'POST',
      '/rest/v1/wallet/transactions/export',
      body: body.isEmpty ? null : body,
    );
    return _asMap(res);
  }

  /// `POST /rest/v1/wallet/transfer/{uid}` — Execute a P2P/C2C wallet transfer.
  ///
  /// Supports optional TOTP step-up / transfer authorization headers:
  /// `x-totp-code`, `x-totp-seed`, and `x-transfer-autorization-code`.
  Future<Map<String, dynamic>> transfer(
    String uid, {
    required double amount,
    String? memo,
    String? bid,
    String? speed,
    String? ref,
    String? sess,
    String? totpCode,
    String? totpSeed,
    String? transferAuthorizationCode,
  }) async {
    final encodedUid = Uri.encodeComponent(uid);
    final body = <String, dynamic>{
      'amount': amount,
      if (memo != null) 'memo': memo,
      if (bid != null) 'bid': bid,
      if (speed != null) 'speed': speed,
      if (ref != null) 'ref': ref,
      if (sess != null) 'sess': sess,
      if (totpCode != null) 'totpCode': totpCode,
    };
    final headers = <String, String>{
      if (totpCode != null && totpCode.isNotEmpty) 'x-totp-code': totpCode,
      if (totpSeed != null && totpSeed.isNotEmpty) 'x-totp-seed': totpSeed,
      if (transferAuthorizationCode != null && transferAuthorizationCode.isNotEmpty)
        'x-transfer-autorization-code': transferAuthorizationCode,
    };

    final res = await _http.request(
      'POST',
      '/rest/v1/wallet/transfer/$encodedUid',
      body: body,
      headers: headers.isEmpty ? null : headers,
    );
    return _asMap(res);
  }

  /// `DELETE /rest/v1/wallet/transfer/{tid}/cancel` — Cancel an owned pending transfer.
  Future<Map<String, dynamic>> cancelTransfer(String tid) async {
    final encodedTid = Uri.encodeComponent(tid);
    final res = await _http.request('DELETE', '/rest/v1/wallet/transfer/$encodedTid/cancel');
    return _asMap(res);
  }
}

Map<String, dynamic> _asMap(dynamic value) {
  if (value is Map<String, dynamic>) return value;
  return <String, dynamic>{'data': value};
}
