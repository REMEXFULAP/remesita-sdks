<?php

declare(strict_types=1);

namespace Remesita\Resources;

use Remesita\Http\HttpClient;

abstract class AbstractResource
{
    protected HttpClient $http;

    public function __construct(HttpClient $http)
    {
        $this->http = $http;
    }
}
