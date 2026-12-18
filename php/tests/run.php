<?php

declare(strict_types=1);

// Minimal PSR-4 autoloader for zero-dependency execution (and Composer fallback).
spl_autoload_register(static function (string $class): void {
    $prefixes = [
        'Remesita\\Tests\\' => __DIR__ . '/',
        'Remesita\\' => dirname(__DIR__) . '/src/',
    ];

    foreach ($prefixes as $prefix => $baseDir) {
        if (strpos($class, $prefix) === 0) {
            $relative = substr($class, strlen($prefix));
            $file = $baseDir . str_replace('\\', '/', $relative) . '.php';
            if (is_file($file)) {
                require_once $file;
                return;
            }
        }
    }
});

// Provide a lightweight PHPUnit\Framework\TestCase shim when PHPUnit is not installed.
if (!class_exists('PHPUnit\\Framework\\TestCase')) {
    eval('
        namespace PHPUnit\Framework;

        class AssertionFailedError extends \RuntimeException {}

        class TestCase
        {
            public static int $assertions = 0;

            public static function assertSame($expected, $actual, string $message = ""): void
            {
                self::$assertions++;
                if ($expected !== $actual) {
                    $msg = $message !== "" ? $message . " | " : "";
                    throw new AssertionFailedError($msg . "Expected " . var_export($expected, true) . ", got " . var_export($actual, true));
                }
            }

            public static function assertTrue($condition, string $message = ""): void
            {
                self::$assertions++;
                if ($condition !== true) {
                    throw new AssertionFailedError($message !== "" ? $message : "Expected true, got " . var_export($condition, true));
                }
            }

            public static function assertFalse($condition, string $message = ""): void
            {
                self::$assertions++;
                if ($condition !== false) {
                    throw new AssertionFailedError($message !== "" ? $message : "Expected false, got " . var_export($condition, true));
                }
            }

            public static function assertNotFalse($value, string $message = ""): void
            {
                self::$assertions++;
                if ($value === false) {
                    throw new AssertionFailedError($message !== "" ? $message : "Expected value not to be false");
                }
            }

            public static function assertIsArray($value, string $message = ""): void
            {
                self::$assertions++;
                if (!is_array($value)) {
                    throw new AssertionFailedError($message !== "" ? $message : "Expected array");
                }
            }

            public static function assertCount(int $expectedCount, $haystack, string $message = ""): void
            {
                self::$assertions++;
                $actual = is_array($haystack) || $haystack instanceof \Countable ? count($haystack) : -1;
                if ($actual !== $expectedCount) {
                    throw new AssertionFailedError($message !== "" ? $message : "Expected count $expectedCount, got $actual");
                }
            }

            public static function assertInstanceOf(string $expected, $actual, string $message = ""): void
            {
                self::$assertions++;
                if (!($actual instanceof $expected)) {
                    $got = is_object($actual) ? get_class($actual) : gettype($actual);
                    $msg = $message !== "" ? $message . " | " : "";
                    throw new AssertionFailedError($msg . "Expected instance of $expected, got $got");
                }
            }

            public static function assertArrayNotHasKey($key, array $array, string $message = ""): void
            {
                self::$assertions++;
                if (array_key_exists($key, $array)) {
                    throw new AssertionFailedError($message !== "" ? $message : "Unexpected array key: $key");
                }
            }

            public static function assertStringContainsString(string $needle, string $haystack, string $message = ""): void
            {
                self::$assertions++;
                if (strpos($haystack, $needle) === false) {
                    throw new AssertionFailedError($message !== "" ? $message : "Expected \"$haystack\" to contain \"$needle\"");
                }
            }
        }
    ');
}

require_once __DIR__ . '/RemesitaClientTest.php';

$testClass = \Remesita\Tests\RemesitaClientTest::class;
$reflection = new ReflectionClass($testClass);
$methods = array_filter(
    $reflection->getMethods(ReflectionMethod::IS_PUBLIC),
    static fn (ReflectionMethod $m): bool => strpos($m->getName(), 'test') === 0
);

$passed = 0;
$failed = 0;

foreach ($methods as $method) {
    $instance = new $testClass();
    try {
        $method->invoke($instance);
        echo '[PASS] ' . $method->getName() . PHP_EOL;
        $passed++;
    } catch (Throwable $e) {
        echo '[FAIL] ' . $method->getName() . ': ' . $e->getMessage() . PHP_EOL;
        $failed++;
    }
}

$assertions = \PHPUnit\Framework\TestCase::$assertions;
echo sprintf("Summary: %d passed, %d failed (%d assertions)\n", $passed, $failed, $assertions);

exit($failed > 0 ? 1 : 0);
