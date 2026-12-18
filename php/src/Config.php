<?php

declare(strict_types=1);

namespace Remesita;

use Remesita\Http\CurlTransport;
use Remesita\Http\HttpTransportInterface;
use Remesita\Http\SleeperInterface;
use Remesita\Http\SystemSleeper;

class Config
{
    public const DEFAULT_BASE_URL = 'https://api.remesita.com';
    public const DEFAULT_TIMEOUT = 30.0;
    public const DEFAULT_MAX_RETRIES = 2;

    private string $baseUrl;
    private ?string $apiKey;
    private ?string $apiSecret;
    private ?string $accessToken;
    private float $timeout;
    private int $maxRetries;
    private HttpTransportInterface $transport;
    private SleeperInterface $sleeper;
    /** @var array<string, string> */
    private array $defaultHeaders;

    /**
     * @param array<string, mixed> $options
     */
    public function __construct(array $options = [])
    {
        $baseUrl = isset($options['baseUrl']) ? (string) $options['baseUrl'] : self::DEFAULT_BASE_URL;
        $trimmed = rtrim($baseUrl, '/');
        $this->baseUrl = $trimmed !== '' ? $trimmed : self::DEFAULT_BASE_URL;

        $this->apiKey = isset($options['apiKey']) && $options['apiKey'] !== '' ? (string) $options['apiKey'] : null;
        $this->apiSecret = isset($options['apiSecret']) && $options['apiSecret'] !== '' ? (string) $options['apiSecret'] : null;
        $this->accessToken = isset($options['accessToken']) ? self::normalizeAccessToken((string) $options['accessToken']) : null;
        $this->timeout = isset($options['timeout']) ? (float) $options['timeout'] : self::DEFAULT_TIMEOUT;
        $this->maxRetries = isset($options['maxRetries']) ? max(0, (int) $options['maxRetries']) : self::DEFAULT_MAX_RETRIES;

        $this->transport = isset($options['transport']) && $options['transport'] instanceof HttpTransportInterface
            ? $options['transport']
            : new CurlTransport();

        $this->sleeper = isset($options['sleeper']) && $options['sleeper'] instanceof SleeperInterface
            ? $options['sleeper']
            : new SystemSleeper();

        $this->defaultHeaders = [];
        if (isset($options['headers']) && is_array($options['headers'])) {
            foreach ($options['headers'] as $name => $value) {
                $this->defaultHeaders[(string) $name] = (string) $value;
            }
        }
    }

    public static function normalizeAccessToken(?string $token): ?string
    {
        if ($token === null) {
            return null;
        }
        $stripped = preg_replace('/^Bearer\s+/i', '', trim($token));
        if ($stripped === null) {
            return null;
        }
        $stripped = trim($stripped);
        return $stripped !== '' ? $stripped : null;
    }

    public function getBaseUrl(): string
    {
        return $this->baseUrl;
    }

    public function getApiKey(): ?string
    {
        return $this->apiKey;
    }

    public function getApiSecret(): ?string
    {
        return $this->apiSecret;
    }

    public function getAccessToken(): ?string
    {
        return $this->accessToken;
    }

    public function getTimeout(): float
    {
        return $this->timeout;
    }

    public function getMaxRetries(): int
    {
        return $this->maxRetries;
    }

    public function getTransport(): HttpTransportInterface
    {
        return $this->transport;
    }

    public function getSleeper(): SleeperInterface
    {
        return $this->sleeper;
    }

    /**
     * @return array<string, string>
     */
    public function getDefaultHeaders(): array
    {
        return $this->defaultHeaders;
    }
}
