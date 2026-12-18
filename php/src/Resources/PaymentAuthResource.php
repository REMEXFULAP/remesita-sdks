<?php

declare(strict_types=1);

namespace Remesita\Resources;

class PaymentAuthResource extends AbstractResource
{
    /**
     * Initiate a direct payment capture or quotation.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function initiate(array $payload): array
    {
        if (!array_key_exists('feeAssumedBy', $payload) && array_key_exists('feeAassumedBy', $payload)) {
            $payload['feeAssumedBy'] = $payload['feeAassumedBy'];
            unset($payload['feeAassumedBy']);
        }

        $response = $this->http->request('POST', '/rest/v1/payment/initiate', [], $payload);

        if (array_key_exists('feeAssumedBy', $response) || array_key_exists('feeAassumedBy', $response)) {
            $response['feeAssumedBy'] = $response['feeAssumedBy'] ?? $response['feeAassumedBy'];
        }

        return $response;
    }

    /**
     * Start reusable payer payment authorization flow.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function initAuthorization(array $payload): array
    {
        if (!array_key_exists('feeAssumedBy', $payload) && array_key_exists('feeAassumedBy', $payload)) {
            $payload['feeAssumedBy'] = $payload['feeAassumedBy'];
            unset($payload['feeAassumedBy']);
        }

        $response = $this->http->request('POST', '/rest/v1/payment/authorization/init', [], $payload);

        if (array_key_exists('feeAssumedBy', $response) || array_key_exists('feeAassumedBy', $response)) {
            $response['feeAssumedBy'] = $response['feeAssumedBy'] ?? $response['feeAassumedBy'];
        }

        return $response;
    }

    /**
     * Dispatch a 2FA code to the selected payer channel.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function requestCode(array $payload): array
    {
        return $this->http->request('POST', '/rest/v1/payment/authorization/request', [], $payload);
    }

    /**
     * Validate payer 2FA code and issue reusable paymentAuthorizationToken.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function validateCode(array $payload): array
    {
        return $this->http->request('POST', '/rest/v1/payment/authorization/validate', [], $payload);
    }
}
