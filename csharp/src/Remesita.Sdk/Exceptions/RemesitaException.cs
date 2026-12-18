using System.Text.Json.Nodes;

namespace Remesita.Sdk.Exceptions;

/// <summary>
/// Base exception thrown for Remesita API and soft-200 errors.
/// </summary>
public class RemesitaException : Exception
{
    public int StatusCode { get; }
    public string? Code { get; }
    public int? ErrorCode { get; }
    public string? Field { get; }
    public JsonObject? Payload { get; }

    public RemesitaException(
        string message,
        int statusCode = 0,
        string? code = null,
        int? errorCode = null,
        string? field = null,
        JsonObject? payload = null,
        Exception? innerException = null)
        : base(message, innerException)
    {
        StatusCode = statusCode;
        Code = code;
        ErrorCode = errorCode;
        Field = field;
        Payload = payload;
    }

    internal static RemesitaException FromResponse(
        int statusCode,
        JsonObject? payload,
        string? rawBody,
        TimeSpan? retryAfter = null)
    {
        int? errorCode = null;
        if (payload is not null && payload.TryGetPropertyValue("errorCode", out var errCodeNode) && errCodeNode is not null)
        {
            if (errCodeNode.AsValue().TryGetValue<int>(out var intVal))
            {
                errorCode = intVal;
            }
            else if (int.TryParse(errCodeNode.ToString(), out var parsedVal))
            {
                errorCode = parsedVal;
            }
        }

        var effectiveStatus = statusCode >= 400
            ? statusCode
            : (errorCode is >= 400 ? errorCode.Value : statusCode);

        var code = payload?["code"]?.ToString();
        var field = payload?["field"]?.ToString();
        var message = ExtractMessage(payload, rawBody, effectiveStatus);

        return effectiveStatus switch
        {
            400 or 422 => new ValidationException(message, effectiveStatus, code, errorCode, field, payload),
            401 => new AuthenticationException(message, effectiveStatus, code, errorCode, field, payload),
            403 when string.Equals(code, "KYC_REQUIRED", StringComparison.Ordinal) =>
                new KycRequiredException(message, effectiveStatus, code, errorCode, field, payload),
            403 => new PermissionException(message, effectiveStatus, code, errorCode, field, payload),
            404 => new NotFoundException(message, effectiveStatus, code, errorCode, field, payload),
            429 => new RateLimitException(message, effectiveStatus, code, errorCode, field, payload, retryAfter),
            511 => new TotpRequiredException(message, effectiveStatus, code, errorCode, field, payload),
            _ => new RemesitaException(message, effectiveStatus, code, errorCode, field, payload),
        };
    }

    private static string ExtractMessage(JsonObject? payload, string? rawBody, int statusCode)
    {
        var err = payload?["error"]?.ToString();
        if (!string.IsNullOrWhiteSpace(err))
        {
            return err.Trim();
        }

        var msg = payload?["message"]?.ToString();
        if (!string.IsNullOrWhiteSpace(msg))
        {
            return msg.Trim();
        }

        if (!string.IsNullOrWhiteSpace(rawBody))
        {
            return rawBody.Trim();
        }

        return $"Remesita API request failed with status {statusCode}.";
    }
}

/// <summary>
/// Thrown on HTTP 400 or 422 validation errors.
/// </summary>
public sealed class ValidationException : RemesitaException
{
    public ValidationException(
        string message,
        int statusCode = 400,
        string? code = null,
        int? errorCode = null,
        string? field = null,
        JsonObject? payload = null)
        : base(message, statusCode, code, errorCode, field, payload)
    {
    }
}

/// <summary>
/// Thrown on HTTP 401 authentication errors.
/// </summary>
public sealed class AuthenticationException : RemesitaException
{
    public AuthenticationException(
        string message,
        int statusCode = 401,
        string? code = null,
        int? errorCode = null,
        string? field = null,
        JsonObject? payload = null)
        : base(message, statusCode, code, errorCode, field, payload)
    {
    }
}

/// <summary>
/// Thrown on HTTP 403 permission/forbidden errors.
/// </summary>
public class PermissionException : RemesitaException
{
    public PermissionException(
        string message,
        int statusCode = 403,
        string? code = null,
        int? errorCode = null,
        string? field = null,
        JsonObject? payload = null)
        : base(message, statusCode, code, errorCode, field, payload)
    {
    }
}

/// <summary>
/// Thrown on HTTP 403 when <c>code == "KYC_REQUIRED"</c>.
/// </summary>
public sealed class KycRequiredException : PermissionException
{
    public KycRequiredException(
        string message,
        int statusCode = 403,
        string? code = "KYC_REQUIRED",
        int? errorCode = null,
        string? field = null,
        JsonObject? payload = null)
        : base(message, statusCode, code, errorCode, field, payload)
    {
    }
}

/// <summary>
/// Thrown on HTTP 404 resource not found errors.
/// </summary>
public sealed class NotFoundException : RemesitaException
{
    public NotFoundException(
        string message,
        int statusCode = 404,
        string? code = null,
        int? errorCode = null,
        string? field = null,
        JsonObject? payload = null)
        : base(message, statusCode, code, errorCode, field, payload)
    {
    }
}

/// <summary>
/// Thrown on HTTP 429 rate-limit errors.
/// </summary>
public sealed class RateLimitException : RemesitaException
{
    public TimeSpan? RetryAfter { get; }
    public int? RetryAfterSeconds => RetryAfter is null ? null : (int)Math.Round(RetryAfter.Value.TotalSeconds);

    public RateLimitException(
        string message,
        int statusCode = 429,
        string? code = null,
        int? errorCode = null,
        string? field = null,
        JsonObject? payload = null,
        TimeSpan? retryAfter = null)
        : base(message, statusCode, code, errorCode, field, payload)
    {
        RetryAfter = retryAfter;
    }
}

/// <summary>
/// Thrown on HTTP 511 TOTP step-up verification required errors.
/// </summary>
public sealed class TotpRequiredException : RemesitaException
{
    public TotpRequiredException(
        string message,
        int statusCode = 511,
        string? code = null,
        int? errorCode = null,
        string? field = null,
        JsonObject? payload = null)
        : base(message, statusCode, code, errorCode, field, payload)
    {
    }
}
