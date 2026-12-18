using System.Globalization;
using System.Security.Cryptography;
using System.Text;

namespace Remesita.Sdk.Webhooks;

/// <summary>
/// HMAC-SHA256 webhook signer and constant-time verifier supporting both
/// timestamped (<c>t=&lt;ts&gt;,v1=&lt;hex&gt;</c>) and raw (<c>&lt;hex&gt;</c>) formats.
/// </summary>
public static class WebhookVerifier
{
    /// <summary>
    /// Signs <paramref name="rawBody"/> using HMAC-SHA256 and <paramref name="secret"/>.
    /// </summary>
    public static string SignPayload(
        string rawBody,
        string secret,
        long? timestamp = null,
        bool raw = false)
    {
        ArgumentNullException.ThrowIfNull(rawBody);
        if (string.IsNullOrEmpty(secret))
        {
            throw new ArgumentException("Webhook secret must not be empty.", nameof(secret));
        }

        if (raw)
        {
            return ComputeHmacSha256Hex(secret, rawBody);
        }

        var ts = timestamp ?? DateTimeOffset.UtcNow.ToUnixTimeSeconds();
        var sig = ComputeHmacSha256Hex(secret, $"{ts}.{rawBody}");
        return $"t={ts},v1={sig}";
    }

    /// <summary>
    /// Verifies <paramref name="signatureHeader"/> against <paramref name="rawBody"/> using <paramref name="secret"/>.
    /// </summary>
    public static bool VerifySignature(
        string rawBody,
        string? signatureHeader,
        string? secret,
        int toleranceSeconds = 300,
        long? nowTimestamp = null)
    {
        if (rawBody is null || string.IsNullOrWhiteSpace(signatureHeader) || string.IsNullOrEmpty(secret))
        {
            return false;
        }

        var trimmed = signatureHeader.Trim();

        if (trimmed.Contains("t=", StringComparison.Ordinal) || trimmed.Contains("v1=", StringComparison.Ordinal))
        {
            long? timestamp = null;
            var candidates = new List<string>();

            foreach (var part in trimmed.Split(',', StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries))
            {
                var eqIndex = part.IndexOf('=');
                if (eqIndex <= 0) continue;

                var key = part[..eqIndex].Trim();
                var value = part[(eqIndex + 1)..].Trim();

                if (key == "t" && long.TryParse(value, NumberStyles.Integer, CultureInfo.InvariantCulture, out var parsedTs))
                {
                    timestamp = parsedTs;
                }
                else if (key == "v1" && value.Length > 0)
                {
                    candidates.Add(value.ToLowerInvariant());
                }
            }

            if (timestamp is null || candidates.Count == 0)
            {
                return false;
            }

            if (toleranceSeconds > 0)
            {
                var now = nowTimestamp ?? DateTimeOffset.UtcNow.ToUnixTimeSeconds();
                if (Math.Abs(now - timestamp.Value) > toleranceSeconds)
                {
                    return false;
                }
            }

            var expected = ComputeHmacSha256Hex(secret, $"{timestamp.Value}.{rawBody}");
            foreach (var candidate in candidates)
            {
                if (ConstantTimeEquals(expected, candidate))
                {
                    return true;
                }
            }

            return false;
        }

        var expectedRaw = ComputeHmacSha256Hex(secret, rawBody);
        return ConstantTimeEquals(expectedRaw, trimmed.ToLowerInvariant());
    }

    private static string ComputeHmacSha256Hex(string secret, string message)
    {
        var keyBytes = Encoding.UTF8.GetBytes(secret);
        var messageBytes = Encoding.UTF8.GetBytes(message);
        var hashBytes = HMACSHA256.HashData(keyBytes, messageBytes);
        return Convert.ToHexString(hashBytes).ToLowerInvariant();
    }

    private static bool ConstantTimeEquals(string a, string b)
    {
        var bytesA = Encoding.UTF8.GetBytes(a);
        var bytesB = Encoding.UTF8.GetBytes(b);
        return CryptographicOperations.FixedTimeEquals(bytesA, bytesB);
    }
}
