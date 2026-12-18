<?php

declare(strict_types=1);

namespace Remesita;

use Remesita\Http\HttpClient;
use Remesita\Resources\AccountResource;
use Remesita\Resources\AuthResource;
use Remesita\Resources\OrdersResource;
use Remesita\Resources\PaymentAuthResource;
use Remesita\Resources\PaymentLinksResource;
use Remesita\Resources\WalletResource;

class RemesitaClient
{
    public AuthResource $auth;
    public AccountResource $account;
    public PaymentLinksResource $paymentLinks;
    public PaymentAuthResource $paymentAuth;
    public OrdersResource $orders;
    public WalletResource $wallet;

    private Config $config;
    private HttpClient $http;

    /**
     * @param Config|array<string, mixed> $config
     */
    public function __construct($config = [])
    {
        if ($config instanceof Config) {
            $this->config = $config;
        } elseif (is_array($config)) {
            $this->config = new Config($config);
        } else {
            throw new \InvalidArgumentException('RemesitaClient expects a Config instance or an options array.');
        }

        $this->http = new HttpClient($this->config);

        $this->auth = new AuthResource($this->http);
        $this->account = new AccountResource($this->http);
        $this->paymentLinks = new PaymentLinksResource($this->http);
        $this->paymentAuth = new PaymentAuthResource($this->http);
        $this->orders = new OrdersResource($this->http);
        $this->wallet = new WalletResource($this->http);
    }

    public function getConfig(): Config
    {
        return $this->config;
    }

    public function getHttpClient(): HttpClient
    {
        return $this->http;
    }

    public function getAccessToken(): ?string
    {
        return $this->http->getAccessToken();
    }

    public function setAccessToken(?string $token): void
    {
        $this->http->setAccessToken($token);
    }

    /**
     * Calculate the net merchant amount after applying split distribution items.
     *
     * @param array<int, array<string, mixed>> $distribution
     */
    public static function calculateMerchantAmount(float $totalAmount, array $distribution): float
    {
        $allocated = 0.0;
        foreach ($distribution as $item) {
            if (!is_array($item)) {
                continue;
            }
            if (isset($item['fixed_amount']) && is_numeric($item['fixed_amount'])) {
                $allocated += (float) $item['fixed_amount'];
            }
            $percentage = $item['percentage_amount'] ?? ($item['percentage'] ?? null);
            if ($percentage !== null && is_numeric($percentage)) {
                $allocated += $totalAmount * ((float) $percentage / 100.0);
            }
        }

        $remaining = round(max(0.0, $totalAmount - $allocated), 2);
        return $remaining == 0.0 ? 0.0 : $remaining;
    }
}
