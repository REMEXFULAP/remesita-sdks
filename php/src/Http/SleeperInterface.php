<?php

declare(strict_types=1);

namespace Remesita\Http;

interface SleeperInterface
{
    public function sleep(float $seconds): void;
}
