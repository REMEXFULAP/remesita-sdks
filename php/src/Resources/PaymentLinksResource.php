<?php

declare(strict_types=1);

namespace Remesita\Resources;

class PaymentLinksResource extends AbstractResource
{
    /**
     * Create a hosted checkout payment link.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function create(array $payload): array
    {
        return $this->http->request('POST', '/rest/v1/payment-link', [], $payload);
    }

    /**
     * List payment links owned by a business unit or personal wallet.
     *
     * @return array<mixed>
     */
    public function list(string $businessUnitIdOrWallet, int $pg = 1, int $pgSize = 25): array
    {
        return $this->http->request(
            'GET',
            '/rest/v1/payment/' . rawurlencode($businessUnitIdOrWallet) . '/links',
            [
                'pg' => $pg,
                'pgSize' => $pgSize,
            ]
        );
    }

    /**
     * Delete an owned payment link.
     *
     * @return array<string, mixed>
     */
    public function delete(string $businessUnitId, string $id): array
    {
        return $this->http->request(
            'DELETE',
            '/rest/v1/payment/' . rawurlencode($businessUnitId) . '/link/' . rawurlencode($id)
        );
    }
}
