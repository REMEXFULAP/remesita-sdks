<?php

declare(strict_types=1);

namespace Remesita\Exceptions;

class RateLimitException extends RemesitaException
{
    private ?float $retryAfter;

    /**
     * @param array<string, mixed>|null $responseBody
     * @param array<string, string> $headers
     * @param int|string|null $errorCode
     */
    public function __construct(
        string $message,
        int $statusCode = 429,
        ?float $retryAfter = null,
        ?string $apiCode = null,
        $errorCode = null,
        ?array $responseBody = null,
        ?string $rawBody = null,
        array $headers = [],
        ?\Throwable $previous = null
    ) {
        parent::__construct($message, $statusCode, $apiCode, $errorCode, $responseBody, $rawBody, $headers, $previous);
        $this->retryAfter = $retryAfter;
    }

    public function getRetryAfter(): ?float
    {
        return $this->retryAfter;
    }
}
