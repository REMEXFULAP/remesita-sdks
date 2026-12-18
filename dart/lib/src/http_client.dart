import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'errors.dart';

/// Asynchronous delay function used for rate-limit backoff (injectable for tests).
typedef RemesitaSleeper = Future<void> Function(Duration duration);

/// Outgoing HTTP request passed to a [RemesitaTransport].
class HttpRequestData {
  final String method;
  final Uri uri;
  final Map<String, String> headers;
  final String? body;
  final Duration timeout;

  const HttpRequestData({
    required this.method,
    required this.uri,
    required this.headers,
    this.body,
    required this.timeout,
  });
}

/// Incoming HTTP response returned from a [RemesitaTransport].
class HttpResponseData {
  final int statusCode;
  final Map<String, String> headers;
  final String body;

  const HttpResponseData({
    required this.statusCode,
    required this.headers,
    required this.body,
  });
}

/// Pluggable HTTP transport abstraction for [RemesitaHttpClient].
abstract interface class RemesitaTransport {
  Future<HttpResponseData> send(HttpRequestData request);
  void close();
}

/// Default [RemesitaTransport] backed by `dart:io` [HttpClient].
class DartIoRemesitaTransport implements RemesitaTransport {
  final HttpClient _httpClient;
  final bool _ownsClient;

  DartIoRemesitaTransport({HttpClient? httpClient})
      : _httpClient = httpClient ?? HttpClient(),
        _ownsClient = httpClient == null;

  @override
  Future<HttpResponseData> send(HttpRequestData request) async {
    _httpClient.connectionTimeout = request.timeout;
    final ioRequest = await _httpClient.openUrl(request.method, request.uri).timeout(request.timeout);

    request.headers.forEach((key, value) {
      ioRequest.headers.set(key, value);
    });

    if (request.body != null) {
      ioRequest.add(utf8.encode(request.body!));
    }

    final ioResponse = await ioRequest.close().timeout(request.timeout);
    final responseBody = await ioResponse.transform(utf8.decoder).join().timeout(request.timeout);

    final responseHeaders = <String, String>{};
    ioResponse.headers.forEach((name, values) {
      if (values.isNotEmpty) {
        responseHeaders[name.toLowerCase()] = values.join(', ');
      }
    });

    return HttpResponseData(
      statusCode: ioResponse.statusCode,
      headers: responseHeaders,
      body: responseBody,
    );
  }

  @override
  void close() {
    if (_ownsClient) {
      _httpClient.close(force: true);
    }
  }
}

/// Strips any leading `Bearer ` prefix (case-insensitive) from [token].
String? normalizeBearerToken(String? token) {
  if (token == null) return null;
  var cleaned = token.trim();
  final bearerPrefix = RegExp(r'^bearer\s+', caseSensitive: false);
  while (bearerPrefix.hasMatch(cleaned)) {
    cleaned = cleaned.replaceFirst(bearerPrefix, '').trim();
  }
  return cleaned.isEmpty ? null : cleaned;
}

/// Core HTTP pipeline handling Bearer normalization, lazy authentication,
/// single-retry on HTTP 401, bounded HTTP 429 Retry-After backoff, timeouts,
/// typed errors, and soft-200 error envelopes.
class RemesitaHttpClient {
  static const String defaultBaseUrl = 'https://api.remesita.com';

  final String baseUrl;
  final String? apiKey;
  final String? apiSecret;
  final Duration timeout;
  final int maxRetries;
  final RemesitaTransport _transport;
  final RemesitaSleeper _sleeper;

  String? _accessToken;
  Future<Map<String, dynamic>>? _authInFlight;

  RemesitaHttpClient({
    String? baseUrl,
    this.apiKey,
    this.apiSecret,
    String? accessToken,
    this.timeout = const Duration(seconds: 30),
    this.maxRetries = 3,
    RemesitaTransport? transport,
    RemesitaSleeper? sleeper,
  })  : baseUrl = _normalizeBaseUrl(baseUrl),
        _accessToken = normalizeBearerToken(accessToken),
        _transport = transport ?? DartIoRemesitaTransport(),
        _sleeper = sleeper ?? Future<void>.delayed;

  static String _normalizeBaseUrl(String? raw) {
    final trimmed = (raw ?? defaultBaseUrl).trim();
    if (trimmed.isEmpty) {
      return defaultBaseUrl;
    }
    return trimmed.replaceFirst(RegExp(r'/+$'), '');
  }

  /// Current normalized raw access token (never includes `Bearer `).
  String? get accessToken => _accessToken;

  /// Updates the stored access token after normalizing any `Bearer ` prefix.
  void setAccessToken(String? token) {
    _accessToken = normalizeBearerToken(token);
  }

  bool get hasCredentials =>
      apiKey != null && apiKey!.trim().isNotEmpty && apiSecret != null && apiSecret!.trim().isNotEmpty;

  /// Authenticates against `POST /rest/v1/auth` and stores the normalized token.
  Future<Map<String, dynamic>> authenticate({String? apiKey, String? apiSecret}) async {
    final effectiveKey = (apiKey ?? this.apiKey)?.trim();
    final effectiveSecret = (apiSecret ?? this.apiSecret)?.trim();
    if (effectiveKey == null || effectiveKey.isEmpty || effectiveSecret == null || effectiveSecret.isEmpty) {
      throw const AuthenticationException('Missing apiKey or apiSecret for authentication.');
    }

    final result = await request(
      'POST',
      '/rest/v1/auth',
      body: <String, dynamic>{
        'api_key': effectiveKey,
        'api_secret': effectiveSecret,
      },
      requiresAuth: false,
      allow401Retry: false,
    );

    if (result is! Map<String, dynamic>) {
      throw const AuthenticationException('Unexpected authentication response payload.');
    }

    final rawToken = result['accessToken']?.toString() ?? result['token']?.toString();
    final normalized = normalizeBearerToken(rawToken);
    if (normalized != null) {
      _accessToken = normalized;
      result['accessToken'] = normalized;
    }
    return result;
  }

  Future<Map<String, dynamic>> _ensureAuthenticated({bool forceRefresh = false}) {
    if (!forceRefresh && _authInFlight != null) {
      return _authInFlight!;
    }
    final future = authenticate();
    _authInFlight = future;
    return future.whenComplete(() {
      if (identical(_authInFlight, future)) {
        _authInFlight = null;
      }
    });
  }

  /// Dispatches an HTTP request against the Remesita REST API.
  Future<dynamic> request(
    String method,
    String path, {
    Map<String, dynamic>? query,
    Object? body,
    Map<String, String>? headers,
    bool requiresAuth = true,
    bool allow401Retry = true,
  }) async {
    if (requiresAuth && _accessToken == null && hasCredentials) {
      await _ensureAuthenticated();
    }

    final uri = _buildUri(path, query);
    final encodedBody = body == null ? null : jsonEncode(body);

    var did401Refresh = false;
    var rateLimitAttempt = 0;

    while (true) {
      final requestHeaders = <String, String>{
        'Accept': 'application/json',
        'User-Agent': 'remesita-sdk-dart/1.0.0',
      };
      if (encodedBody != null) {
        requestHeaders['Content-Type'] = 'application/json';
      }
      if (requiresAuth && _accessToken != null) {
        requestHeaders['Authorization'] = 'Bearer $_accessToken';
      }
      if (headers != null) {
        headers.forEach((key, value) {
          if (value.isNotEmpty) {
            requestHeaders[key] = value;
          }
        });
      }

      final response = await _transport.send(
        HttpRequestData(
          method: method.toUpperCase(),
          uri: uri,
          headers: requestHeaders,
          body: encodedBody,
          timeout: timeout,
        ),
      );

      if (response.statusCode == 401 && requiresAuth && allow401Retry && !did401Refresh && hasCredentials) {
        did401Refresh = true;
        await _ensureAuthenticated(forceRefresh: true);
        continue;
      }

      final retryAfter = _parseRetryAfter(response.headers);
      if (response.statusCode == 429 && rateLimitAttempt < maxRetries) {
        rateLimitAttempt++;
        await _sleeper(retryAfter ?? const Duration(seconds: 1));
        continue;
      }

      final decoded = _tryDecodeJson(response.body);
      final payloadMap = decoded is Map<String, dynamic> ? decoded : null;

      if (response.statusCode < 200 || response.statusCode >= 300) {
        throw buildRemesitaException(
          statusCode: response.statusCode,
          payload: payloadMap,
          rawBody: response.body,
          retryAfter: retryAfter,
        );
      }

      if (payloadMap != null && payloadMap['success'] == false) {
        throw buildRemesitaException(
          statusCode: response.statusCode,
          payload: payloadMap,
          rawBody: response.body,
          retryAfter: retryAfter,
        );
      }

      return decoded;
    }
  }

  Uri _buildUri(String path, Map<String, dynamic>? query) {
    final normalizedPath = path.startsWith('/') ? path : '/$path';
    final baseUri = Uri.parse('$baseUrl$normalizedPath');
    if (query == null || query.isEmpty) {
      return baseUri;
    }

    final params = <String, String>{};
    query.forEach((key, value) {
      if (value != null) {
        params[key] = value.toString();
      }
    });
    if (params.isEmpty) {
      return baseUri;
    }
    return baseUri.replace(queryParameters: params);
  }

  Duration? _parseRetryAfter(Map<String, String> headers) {
    final raw = headers['retry-after'];
    if (raw == null) return null;
    final trimmed = raw.trim();
    if (trimmed.isEmpty) return null;
    final seconds = int.tryParse(trimmed);
    if (seconds != null) {
      return Duration(seconds: seconds < 0 ? 0 : seconds);
    }
    final parsedFloat = double.tryParse(trimmed);
    if (parsedFloat != null && parsedFloat.isFinite) {
      final ms = (parsedFloat * 1000).round();
      return Duration(milliseconds: ms < 0 ? 0 : ms);
    }
    try {
      final target = HttpDate.parse(trimmed);
      final diff = target.difference(DateTime.now().toUtc());
      return diff.isNegative ? Duration.zero : diff;
    } catch (_) {
      return null;
    }
  }

  dynamic _tryDecodeJson(String rawBody) {
    final trimmed = rawBody.trim();
    if (trimmed.isEmpty) return <String, dynamic>{};
    try {
      return jsonDecode(trimmed);
    } catch (_) {
      return null;
    }
  }

  void close() {
    _transport.close();
  }
}
