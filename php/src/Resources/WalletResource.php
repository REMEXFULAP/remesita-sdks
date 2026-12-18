<?php

declare(strict_types=1);

namespace Remesita\Resources;

class WalletResource extends AbstractResource
{
    /**
     * Get wallet address, balances, remaining quota, and last 5 transactions.
     *
     * @return array<string, mixed>
     */
    public function get(): array
    {
        return $this->http->request('GET', '/rest/v1/wallet');
    }

    /**
     * List paginated and filtered wallet transactions.
     *
     * @param array<string, mixed> $filters
     * @return array<mixed>
     */
    public function transactions(int $pg = 1, int $pgSize = 25, array $filters = []): array
    {
        return $this->http->request(
            'GET',
            '/rest/v1/wallet/transactions/' . $pg . '/' . $pgSize,
            $filters
        );
    }

    /**
     * Trigger wallet transactions export via email.
     *
     * @param array<string, mixed> $payload
     * @return array<string, mixed>
     */
    public function exportTransactions(array $payload = []): array
    {
        return $this->http->request('POST', '/rest/v1/wallet/transactions/export', [], $payload);
    }

    /**
     * Execute a P2P/C2C wallet transfer.
     *
     * @param array<string, mixed> $payload
     * @param array<string, string> $totpHeaders Optional headers: x-totp-code, x-totp-seed, x-transfer-autorization-code
     * @return array<string, mixed>
     */
    public function transfer(string $uid, array $payload, array $totpHeaders = []): array
    {
        $headers = $this->normalizeTotpHeaders($totpHeaders);

        return $this->http->request(
            'POST',
            '/rest/v1/wallet/transfer/' . rawurlencode($uid),
            [],
            $payload,
            $headers
        );
    }

    /**
     * Cancel an owned scheduled pending wallet transfer.
     *
     * @return array<string, mixed>
     */
    public function cancelTransfer(string $tid): array
    {
        return $this->http->request(
            'DELETE',
            '/rest/v1/wallet/transfer/' . rawurlencode($tid) . '/cancel'
        );
    }

    /**
     * @param array<string, string> $totpHeaders
     * @return array<string, string>
     */
    private function normalizeTotpHeaders(array $totpHeaders): array
    {
        $aliasMap = [
            'x-totp-code' => 'x-totp-code',
            'totpcode' => 'x-totp-code',
            'x-totp-seed' => 'x-totp-seed',
            'totpseed' => 'x-totp-seed',
            'x-transfer-autorization-code' => 'x-transfer-autorization-code',
            'x-transfer-authorization-code' => 'x-transfer-autorization-code',
            'transferautorizationcode' => 'x-transfer-autorization-code',
            'transferauthorizationcode' => 'x-transfer-autorization-code',
        ];

        $normalized = [];
        foreach ($totpHeaders as $key => $value) {
            if ($value === '') {
                continue;
            }
            $lower = strtolower((string) $key);
            $target = $aliasMap[$lower] ?? $lower;
            $normalized[$target] = (string) $value;
        }

        return $normalized;
    }
}
