<?php

declare(strict_types=1);

namespace Remesita\Resources;

class AuthResource extends AbstractResource
{
    /**
     * Exchange api_key and api_secret for a short-lived accessToken.
     *
     * @return array<string, mixed>
     */
    public function authenticate(?string $apiKey = null, ?string $apiSecret = null): array
    {
        return $this->http->authenticate($apiKey, $apiSecret);
    }
}
