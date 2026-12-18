<?php

declare(strict_types=1);

namespace Remesita\Resources;

class AccountResource extends AbstractResource
{
    /**
     * Get authenticated customer profile.
     *
     * @return array<string, mixed>
     */
    public function me(): array
    {
        return $this->http->request('GET', '/rest/v1/me');
    }

    /**
     * Update authenticated customer profile fields.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function updateProfile(array $payload): array
    {
        return $this->http->request('PATCH', '/rest/v1/me', [], $payload);
    }

    /**
     * List business units owned by the authenticated user.
     *
     * @return array<mixed>
     */
    public function listBusinesses(): array
    {
        return $this->http->request('GET', '/rest/v1/business');
    }

    /**
     * Look up customer public details by referral/customer code.
     *
     * @return array<string, mixed>
     */
    public function lookupCode(string $code): array
    {
        return $this->http->request('GET', '/rest/v1/user/lookup-code/' . rawurlencode($code));
    }

    /**
     * Get consolidated wallet/account balance.
     *
     * @return array<string, mixed>
     */
    public function balance(): array
    {
        return $this->http->request('GET', '/rest/v1/balance');
    }

    /**
     * Get level limits and enabled SKUs for the customer.
     *
     * @return array<string, mixed>
     */
    public function limits(?string $locale = null): array
    {
        $query = $locale !== null ? ['locale' => $locale] : [];
        return $this->http->request('GET', '/rest/v1/limits', $query);
    }
}
