<?php

declare(strict_types=1);

namespace Remesita\Resources;

class OrdersResource extends AbstractResource
{
    /**
     * Create and enqueue a disbursement or service order.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function create(array $payload): array
    {
        return $this->http->request('PUT', '/rest/v1/operation/order', [], $payload);
    }

    /**
     * Get order status and details by reference.
     *
     * @return array<string, mixed>
     */
    public function get(string $reference): array
    {
        return $this->http->request('GET', '/rest/v1/operation/order/' . rawurlencode($reference));
    }

    /**
     * Calculate a live quotation/budget for a service SKU.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function budget(array $payload): array
    {
        return $this->http->request('POST', '/rest/v1/operation/budget', [], $payload);
    }

    /**
     * List paginated P2P operations.
     *
     * @param array<string, mixed> $query
     * @return array<mixed>
     */
    public function listP2p(array $query = []): array
    {
        return $this->http->request('GET', '/rest/v1/operation/p2p', $query);
    }

    /**
     * List cash delivery zones for a country ISO2 code.
     *
     * @param array<string, mixed> $query
     * @return array<mixed>
     */
    public function deliveryZones(string $iso2, array $query = []): array
    {
        return $this->http->request(
            'GET',
            '/rest/v1/operation/delivery-zone/' . rawurlencode($iso2),
            $query,
            null,
            [],
            false
        );
    }
}
