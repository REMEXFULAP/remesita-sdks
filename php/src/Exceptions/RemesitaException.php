<?php

declare(strict_types=1);

namespace Remesita\Exceptions;

class RemesitaException extends \RuntimeException
{
    private int $statusCode;
    private ?string $apiCode;
    /** @var int|string|null */
    private $errorCode;
    /** @var array<string, mixed>|null */
    private ?array $responseBody;
    private ?string $rawBody;
    /** @var array<string, string> */
    private array $headers;

    /**
     * @param array<string, mixed>|null $responseBody
     * @param array<string, string> $headers
     * @param int|string|null $errorCode
     */
    public function __construct(
        string $message,
        int $statusCode = 0,
        ?string $apiCode = null,
        $errorCode = null,
        ?array $responseBody = null,
        ?string $rawBody = null,
        array $headers = [],
        ?\Throwable $previous = null
    ) {
        parent::__construct($message, $statusCode, $previous);
        $this->statusCode = $statusCode;
        $this->apiCode = $apiCode;
        $this->errorCode = $errorCode;
        $this->responseBody = $responseBody;
        $this->rawBody = $rawBody;
        $this->headers = $headers;
    }

    public function getStatusCode(): int
    {
        return $this->statusCode;
    }

    public function getApiCode(): ?string
    {
        return $this->apiCode;
    }

    /**
     * @return int|string|null
     */
    public function getErrorCode()
    {
        return $this->errorCode;
    }

    /**
     * @return array<string, mixed>|null
     */
    public function getResponseBody(): ?array
    {
        return $this->responseBody;
    }

    public function getRawBody(): ?string
    {
        return $this->rawBody;
    }

    /**
     * @return array<string, string>
     */
    public function getHeaders(): array
    {
        return $this->headers;
    }
}
