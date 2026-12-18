<?php

declare(strict_types=1);

namespace Remesita\Http;

use Remesita\Config;
use Remesita\Exceptions\AuthenticationException;
use Remesita\Exceptions\KycRequiredException;
use Remesita\Exceptions\NotFoundException;
use Remesita\Exceptions\PermissionException;
use Remesita\Exceptions\RateLimitException;
use Remesita\Exceptions\RemesitaException;
use Remesita\Exceptions\TotpRequiredException;
use Remesita\Exceptions\ValidationException;

class HttpClient
{
    public const SDK_USER_AGENT = 'remesita-sdk-php/1.1.0';

    private Config $config;
    private ?string $accessToken;

    public function __construct(Config $config)
    {
        $this->config = $config;
        $this->accessToken = $config->getAccessToken();
    }

    public function getConfig(): Config
    {
        return $this->config;
    }

    public function getAccessToken(): ?string
    {
        return $this->accessToken;
    }

    public function setAccessToken(?string $token): void
    {
        $this->accessToken = Config::normalizeAccessToken($token);
    }

    /**
     * @return array<string, mixed>
     */
    public function authenticate(?string $apiKey = null, ?string $apiSecret = null): array
    {
        $key = $apiKey !== null && $apiKey !== '' ? $apiKey : $this->config->getApiKey();
        $secret = $apiSecret !== null && $apiSecret !== '' ? $apiSecret : $this->config->getApiSecret();

        if ($key === null || $key === '' || $secret === null || $secret === '') {
            throw new AuthenticationException('API key and API secret are required for authentication.', 401);
        }

        $data = $this->request(
            'POST',
            '/rest/v1/auth',
            [],
            [
                'api_key' => $key,
                'api_secret' => $secret,
            ],
            [],
            false
        );

        if (isset($data['accessToken']) && is_string($data['accessToken'])) {
            $normalized = Config::normalizeAccessToken($data['accessToken']);
            $this->accessToken = $normalized;
            if ($normalized !== null) {
                $data['accessToken'] = $normalized;
            }
        }

        return $data;
    }

    /**
     * @param array<string, mixed> $query
     * @param array<string, mixed>|null $body
     * @param array<string, string> $headers
     * @return array<mixed>
     */
    public function request(
        string $method,
        string $path,
        array $query = [],
        ?array $body = null,
        array $headers = [],
        bool $requiresAuth = true
    ): array {
        if ($requiresAuth && $this->accessToken === null && $this->config->getApiKey() !== null && $this->config->getApiSecret() !== null) {
            $this->authenticate();
        }

        $url = $this->buildUrl($path, $query);
        $encodedBody = null;
        if ($body !== null) {
            $payload = $body === [] ? new \stdClass() : $body;
            $json = json_encode($payload);
            if ($json === false) {
                throw new RemesitaException('Failed to JSON-encode request payload: ' . json_last_error_msg());
            }
            $encodedBody = $json;
        }

        $hasRetriedAuth = false;
        $rateLimitAttempt = 0;

        while (true) {
            $requestHeaders = $this->buildHeaders($encodedBody !== null, $headers);
            $response = $this->config->getTransport()->send(
                strtoupper($method),
                $url,
                $requestHeaders,
                $encodedBody,
                $this->config->getTimeout()
            );

            $status = $response->getStatusCode();

            if (
                $status === 401
                && $requiresAuth
                && !$hasRetriedAuth
                && $this->config->getApiKey() !== null
                && $this->config->getApiSecret() !== null
            ) {
                $hasRetriedAuth = true;
                $this->accessToken = null;
                $this->authenticate();
                continue;
            }

            if ($status === 429 && $rateLimitAttempt < $this->config->getMaxRetries()) {
                $delay = $this->parseRetryAfter($response->getHeader('retry-after'), $rateLimitAttempt);
                $rateLimitAttempt++;
                $this->config->getSleeper()->sleep($delay);
                continue;
            }

            $decoded = $this->decodeJson($response->getBody());

            if ($status >= 200 && $status < 300) {
                if (is_array($decoded) && array_key_exists('success', $decoded) && $decoded['success'] === false) {
                    throw $this->buildException($status, $decoded, $response);
                }
                return is_array($decoded) ? $decoded : [];
            }

            throw $this->buildException($status, is_array($decoded) ? $decoded : null, $response);
        }
    }

    /**
     * @param array<string, mixed> $query
     */
    private function buildUrl(string $path, array $query): string
    {
        $url = $this->config->getBaseUrl() . '/' . ltrim($path, '/');
        $filtered = [];
        foreach ($query as $key => $value) {
            if ($value !== null) {
                $filtered[$key] = $value;
            }
        }
        if ($filtered !== []) {
            $url .= '?' . http_build_query($filtered);
        }
        return $url;
    }

    /**
     * @param array<string, string> $extraHeaders
     * @return array<string, string>
     */
    private function buildHeaders(bool $hasJsonBody, array $extraHeaders): array
    {
        $headers = $this->config->getDefaultHeaders();
        $headers['Accept'] = 'application/json';
        $headers['User-Agent'] = self::SDK_USER_AGENT;

        if ($hasJsonBody) {
            $headers['Content-Type'] = 'application/json';
        }

        if ($this->accessToken !== null) {
            $headers['Authorization'] = 'Bearer ' . $this->accessToken;
        }

        foreach ($extraHeaders as $name => $value) {
            $headers[$name] = $value;
        }

        return $headers;
    }

    /**
     * @return array<mixed>|null
     */
    private function decodeJson(string $rawBody): ?array
    {
        $trimmed = trim($rawBody);
        if ($trimmed === '') {
            return null;
        }

        $decoded = json_decode($trimmed, true);
        if (json_last_error() !== JSON_ERROR_NONE || !is_array($decoded)) {
            return null;
        }

        return $decoded;
    }

    private function parseRetryAfter(?string $headerValue, int $attempt): float
    {
        if ($headerValue !== null) {
            $trimmed = trim($headerValue);
            if ($trimmed !== '' && is_numeric($trimmed)) {
                return max(0.0, (float) $trimmed);
            }
            $timestamp = strtotime($trimmed);
            if ($timestamp !== false) {
                return max(0.0, (float) ($timestamp - time()));
            }
        }

        return min(30.0, 0.5 * (2 ** $attempt));
    }

    /**
     * @param array<mixed>|null $decoded
     */
    private function buildException(int $status, ?array $decoded, HttpResponse $response): RemesitaException
    {
        $apiCode = null;
        $errorCode = null;
        $message = 'Remesita API error (HTTP ' . $status . ')';

        if ($decoded !== null) {
            if (isset($decoded['code']) && is_string($decoded['code'])) {
                $apiCode = $decoded['code'];
            }
            if (isset($decoded['errorCode']) && (is_int($decoded['errorCode']) || is_string($decoded['errorCode']))) {
                $errorCode = $decoded['errorCode'];
            }
            if (isset($decoded['error']) && is_string($decoded['error']) && $decoded['error'] !== '') {
                $message = $decoded['error'];
            } elseif (isset($decoded['message']) && is_string($decoded['message']) && $decoded['message'] !== '') {
                $message = $decoded['message'];
            }
        }

        $headers = $response->getHeaders();
        $rawBody = $response->getBody();

        if ($apiCode === 'KYC_REQUIRED') {
            return new KycRequiredException($message, $status, $apiCode, $errorCode, $decoded, $rawBody, $headers);
        }

        switch ($status) {
            case 400:
            case 422:
                return new ValidationException($message, $status, $apiCode, $errorCode, $decoded, $rawBody, $headers);
            case 401:
                return new AuthenticationException($message, $status, $apiCode, $errorCode, $decoded, $rawBody, $headers);
            case 403:
                return new PermissionException($message, $status, $apiCode, $errorCode, $decoded, $rawBody, $headers);
            case 404:
                return new NotFoundException($message, $status, $apiCode, $errorCode, $decoded, $rawBody, $headers);
            case 429:
                $retryAfterHeader = $response->getHeader('retry-after');
                $retryAfter = ($retryAfterHeader !== null && is_numeric(trim($retryAfterHeader)))
                    ? max(0.0, (float) trim($retryAfterHeader))
                    : null;
                return new RateLimitException($message, $status, $retryAfter, $apiCode, $errorCode, $decoded, $rawBody, $headers);
            case 511:
                return new TotpRequiredException($message, $status, $apiCode, $errorCode, $decoded, $rawBody, $headers);
            default:
                return new RemesitaException($message, $status, $apiCode, $errorCode, $decoded, $rawBody, $headers);
        }
    }
}
