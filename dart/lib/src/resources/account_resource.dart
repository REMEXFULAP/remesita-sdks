import '../http_client.dart';

/// Account, profile, business units, balance, and limits resource.
class AccountResource {
  final RemesitaHttpClient _http;

  const AccountResource(this._http);

  /// `GET /rest/v1/me` — Get authenticated customer profile.
  Future<Map<String, dynamic>> getProfile() async {
    final res = await _http.request('GET', '/rest/v1/me');
    return _asMap(res);
  }

  /// `PATCH /rest/v1/me` — Update authenticated customer profile fields.
  Future<Map<String, dynamic>> updateProfile({
    String? name,
    String? gender,
    String? countryIso,
    String? phone,
  }) async {
    final body = <String, dynamic>{
      if (name != null) 'name': name,
      if (gender != null) 'gender': gender,
      if (countryIso != null) 'countryIso': countryIso,
      if (phone != null) 'phone': phone,
    };
    final res = await _http.request('PATCH', '/rest/v1/me', body: body);
    return _asMap(res);
  }

  /// `GET /rest/v1/business` — List business units owned by the authenticated user.
  Future<List<Map<String, dynamic>>> listBusinesses() async {
    final res = await _http.request('GET', '/rest/v1/business');
    if (res is List) {
      return res.whereType<Map<String, dynamic>>().toList();
    }
    if (res is Map<String, dynamic> && res['items'] is List) {
      return (res['items'] as List).whereType<Map<String, dynamic>>().toList();
    }
    return const <Map<String, dynamic>>[];
  }

  /// `GET /rest/v1/user/lookup-code/{code}` — Look up public customer details by code.
  Future<Map<String, dynamic>> lookupByCode(String code) async {
    final encoded = Uri.encodeComponent(code);
    final res = await _http.request('GET', '/rest/v1/user/lookup-code/$encoded');
    return _asMap(res);
  }

  /// `GET /rest/v1/balance` — Get consolidated wallet/account balance.
  Future<Map<String, dynamic>> getBalance() async {
    final res = await _http.request('GET', '/rest/v1/balance');
    return _asMap(res);
  }

  /// `GET /rest/v1/limits` — Get level limits and enabled SKUs.
  Future<Map<String, dynamic>> getLimits({String? locale}) async {
    final res = await _http.request(
      'GET',
      '/rest/v1/limits',
      query: <String, dynamic>{
        if (locale != null) 'locale': locale,
      },
    );
    return _asMap(res);
  }
}

Map<String, dynamic> _asMap(dynamic value) {
  if (value is Map<String, dynamic>) return value;
  return <String, dynamic>{'data': value};
}
