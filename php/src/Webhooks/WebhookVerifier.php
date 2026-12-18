<?php

declare(strict_types=1);

namespace Remesita\Webhooks;

class WebhookVerifier
{
    public const DEFAULT_TOLERANCE_SECONDS = 300;

    /**
     * Verify an incoming Remesita webhook HMAC-SHA256 signature.
     *
     * Supports both:
     * - Timestamped header format: `t=<unix_ts>,v1=<hex>` (signed over `<ts>.<rawBody>`)
     * - Raw hex signature format: `<hex>` (signed over `<rawBody>`)
     */
    public static function verifySignature(
        string $rawBody,
        string $signatureHeader,
        string $secret,
        int $toleranceSeconds = self::DEFAULT_TOLERANCE_SECONDS,
        ?int $nowTimestamp = null
    ): bool {
        $header = trim($signatureHeader);
        if ($header === '' || $secret === '') {
            return false;
        }

        if (strpos($header, 't=') !== false || strpos($header, 'v1=') !== false) {
            $timestampStr = null;
            $signatures = [];

            foreach (explode(',', $header) as $part) {
                $pair = explode('=', trim($part), 2);
                if (count($pair) !== 2) {
                    continue;
                }
                $key = trim($pair[0]);
                $val = trim($pair[1]);
                if ($key === 't' && preg_match('/^\d+$/', $val) === 1) {
                    $timestampStr = $val;
                } elseif ($key === 'v1' && $val !== '') {
                    $signatures[] = strtolower($val);
                }
            }

            if ($timestampStr === null || $signatures === []) {
                return false;
            }

            $timestamp = (int) $timestampStr;
            if ($toleranceSeconds > 0) {
                $now = $nowTimestamp !== null ? $nowTimestamp : time();
                if (abs($now - $timestamp) > $toleranceSeconds) {
                    return false;
                }
            }

            $expected = hash_hmac('sha256', $timestamp . '.' . $rawBody, $secret);
            foreach ($signatures as $sig) {
                if (hash_equals($expected, $sig)) {
                    return true;
                }
            }

            return false;
        }

        $candidate = preg_replace('/^sha256=/i', '', $header);
        $candidate = strtolower($candidate !== null ? $candidate : $header);
        if ($candidate === '' || !ctype_xdigit($candidate)) {
            return false;
        }

        $expected = hash_hmac('sha256', $rawBody, $secret);
        return hash_equals($expected, $candidate);
    }

    /**
     * Sign a raw webhook payload.
     *
     * When $timestamp is provided, emits `t=<ts>,v1=<hex>` signed over `<ts>.<rawBody>`.
     * When $timestamp is null, emits raw `<hex>` signed over `<rawBody>`.
     */
    public static function signPayload(string $rawBody, string $secret, ?int $timestamp = null): string
    {
        if ($timestamp !== null) {
            $sig = hash_hmac('sha256', $timestamp . '.' . $rawBody, $secret);
            return 't=' . $timestamp . ',v1=' . $sig;
        }

        return hash_hmac('sha256', $rawBody, $secret);
    }
}
