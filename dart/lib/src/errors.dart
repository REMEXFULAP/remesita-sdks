/// Typed exception hierarchy for Remesita API and transport errors.
class RemesitaException implements Exception {
  /// HTTP status code (or synthetic errorCode from soft-200 envelope).
  final int statusCode;

  /// Machine-readable error code returned by the API, if any.
  final String? code;

  /// Numeric errorCode field returned in the JSON payload, if any.
  final int? errorCode;

  /// Human-readable error message.
  final String message;

  /// Optional field name associated with validation errors.
  final String? field;

  /// Decoded JSON payload or raw response wrapper, if available.
  final Map<String, dynamic>? payload;

  const RemesitaException(
    this.message, {
    this.statusCode = 0,
    this.code,
    this.errorCode,
    this.field,
    this.payload,
  });

  @override
  String toString() {
    final parts = <String>[
      '$runtimeType(statusCode: $statusCode',
      if (code != null) 'code: $code',
      if (errorCode != null) 'errorCode: $errorCode',
      'message: $message)',
    ];
    return parts.join(', ');
  }
}

/// Raised for HTTP 400 or 422 validation errors.
class ValidationException extends RemesitaException {
  const ValidationException(
    super.message, {
    super.statusCode = 400,
    super.code,
    super.errorCode,
    super.field,
    super.payload,
  });
}

/// Raised for HTTP 401 authentication errors.
class AuthenticationException extends RemesitaException {
  const AuthenticationException(
    super.message, {
    super.statusCode = 401,
    super.code,
    super.errorCode,
    super.field,
    super.payload,
  });
}

/// Raised for HTTP 403 permission/forbidden errors.
class PermissionException extends RemesitaException {
  const PermissionException(
    super.message, {
    super.statusCode = 403,
    super.code,
    super.errorCode,
    super.field,
    super.payload,
  });
}

/// Raised for HTTP 403 when `code == "KYC_REQUIRED"`.
class KycRequiredException extends PermissionException {
  const KycRequiredException(
    super.message, {
    super.statusCode = 403,
    super.code = 'KYC_REQUIRED',
    super.errorCode,
    super.field,
    super.payload,
  });
}

/// Raised for HTTP 404 resource not found errors.
class NotFoundException extends RemesitaException {
  const NotFoundException(
    super.message, {
    super.statusCode = 404,
    super.code,
    super.errorCode,
    super.field,
    super.payload,
  });
}

/// Raised for HTTP 429 rate-limit errors.
class RateLimitException extends RemesitaException {
  /// Parsed `Retry-After` duration when provided by the server.
  final Duration? retryAfter;

  const RateLimitException(
    super.message, {
    super.statusCode = 429,
    super.code,
    super.errorCode,
    super.field,
    super.payload,
    this.retryAfter,
  });

  /// Convenience getter for `Retry-After` in whole seconds.
  int? get retryAfterSeconds => retryAfter?.inSeconds;
}

/// Raised for HTTP 511 TOTP step-up verification required errors.
class TotpRequiredException extends RemesitaException {
  const TotpRequiredException(
    super.message, {
    super.statusCode = 511,
    super.code,
    super.errorCode,
    super.field,
    super.payload,
  });
}

/// Maps an HTTP status code and optional decoded JSON body into a typed [RemesitaException].
RemesitaException buildRemesitaException({
  required int statusCode,
  Map<String, dynamic>? payload,
  String? rawBody,
  Duration? retryAfter,
}) {
  final rawErrorCode = payload?['errorCode'];
  final parsedErrorCode = rawErrorCode is int
      ? rawErrorCode
      : (rawErrorCode is num ? rawErrorCode.toInt() : int.tryParse('${rawErrorCode ?? ''}'));
  final effectiveStatus = statusCode >= 400
      ? statusCode
      : (parsedErrorCode != null && parsedErrorCode >= 400 ? parsedErrorCode : statusCode);

  final code = payload?['code']?.toString();
  final field = payload?['field']?.toString();
  final message = _extractMessage(payload, rawBody, effectiveStatus);

  switch (effectiveStatus) {
    case 400:
    case 422:
      return ValidationException(
        message,
        statusCode: effectiveStatus,
        code: code,
        errorCode: parsedErrorCode,
        field: field,
        payload: payload,
      );
    case 401:
      return AuthenticationException(
        message,
        statusCode: effectiveStatus,
        code: code,
        errorCode: parsedErrorCode,
        field: field,
        payload: payload,
      );
    case 403:
      if (code == 'KYC_REQUIRED') {
        return KycRequiredException(
          message,
          statusCode: effectiveStatus,
          code: code,
          errorCode: parsedErrorCode,
          field: field,
          payload: payload,
        );
      }
      return PermissionException(
        message,
        statusCode: effectiveStatus,
        code: code,
        errorCode: parsedErrorCode,
        field: field,
        payload: payload,
      );
    case 404:
      return NotFoundException(
        message,
        statusCode: effectiveStatus,
        code: code,
        errorCode: parsedErrorCode,
        field: field,
        payload: payload,
      );
    case 429:
      return RateLimitException(
        message,
        statusCode: effectiveStatus,
        code: code,
        errorCode: parsedErrorCode,
        field: field,
        payload: payload,
        retryAfter: retryAfter,
      );
    case 511:
      return TotpRequiredException(
        message,
        statusCode: effectiveStatus,
        code: code,
        errorCode: parsedErrorCode,
        field: field,
        payload: payload,
      );
    default:
      return RemesitaException(
        message,
        statusCode: effectiveStatus,
        code: code,
        errorCode: parsedErrorCode,
        field: field,
        payload: payload,
      );
  }
}

String _extractMessage(Map<String, dynamic>? payload, String? rawBody, int statusCode) {
  if (payload != null) {
    final err = payload['error'];
    if (err is String && err.trim().isNotEmpty) {
      return err.trim();
    }
    final msg = payload['message'];
    if (msg is String && msg.trim().isNotEmpty) {
      return msg.trim();
    }
  }
  if (rawBody != null && rawBody.trim().isNotEmpty) {
    return rawBody.trim();
  }
  return 'Remesita API request failed with status $statusCode';
}
