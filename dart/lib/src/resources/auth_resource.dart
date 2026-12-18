import '../http_client.dart';
import '../models.dart';

/// Authentication resource (`POST /rest/v1/auth`).
class AuthResource {
  final RemesitaHttpClient _http;

  const AuthResource(this._http);

  /// Exchanges `apiKey` and `apiSecret` for a normalized `accessToken`.
  Future<AuthResult> authenticate({String? apiKey, String? apiSecret}) async {
    final data = await _http.authenticate(apiKey: apiKey, apiSecret: apiSecret);
    return AuthResult.fromJson(data);
  }
}
