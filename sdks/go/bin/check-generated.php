<?php

declare(strict_types=1);

use Symfony\Component\Yaml\Yaml;

require __DIR__ . '/../../../vendor/autoload.php';

$dir = dirname(__DIR__);
$config = Yaml::parseFile("$dir/openapi-config.yaml");
if (trim(file_get_contents("$dir/VERSION")) !== $config['additionalProperties']['packageVersion']) {
    throw new RuntimeException('Go packageVersion does not match VERSION');
}

// Verify the generator consumed the operation extension, including on PUTs.
$methods = [];
foreach (glob("$dir/api_*.go") as $file) {
    preg_match_all('/^func \(a \*\w+Service\) (\w+)Execute\(.*?^}/ms', file_get_contents($file), $matches, PREG_SET_ORDER);
    foreach ($matches as [$method, $name]) {
        $methods[strtolower($name)] = $method;
    }
}
foreach (Yaml::parseFile("$dir/openapi-go.yaml")['paths'] as $path) {
    foreach ($path as $operation) {
        if (!isset($operation['operationId'])) {
            continue;
        }
        $id = $operation['operationId'];
        $method = $methods[strtolower($id)] ?? '';
        $shape = $operation['x-sign-go-upload'] ?? null;
        if (!$method || substr_count($method, 'prepareMultipart(') !== (int) isset($shape)) {
            throw new RuntimeException("$id: unexpected or missing upload branch");
        }
        if ($shape) {
            $args = sprintf('prepareMultipart(body, "%s", %s, body.%s%s)',
                $shape['wireName'], $shape['array'] ? 'true' : 'false',
                $shape['goField'], $shape['array'] ? '...' : '');
            if (strpos($method, $args) === false) {
                throw new RuntimeException("$id: incorrect generated file access");
            }
        }
    }
}
