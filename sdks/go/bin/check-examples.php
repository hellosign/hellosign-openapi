<?php

declare(strict_types=1);

use Symfony\Component\Yaml\Yaml;

require __DIR__ . '/../../../vendor/autoload.php';

function goSamples(string $filename, bool $inline): array
{
    $samples = [];
    foreach (Yaml::parseFile($filename)['paths'] as $path) {
        foreach ($path as $operation) {
            if (!isset($operation['operationId'])) {
                continue;
            }
            $id = $operation['operationId'];
            foreach ($operation['x-codeSamples'] ?? [] as $sample) {
                if ($sample['lang'] !== 'Go') {
                    continue;
                }
                if (isset($samples[$id]) || $sample['label'] !== 'Go') {
                    throw new RuntimeException("$id: invalid Go sample");
                }
                $samples[$id] = $inline ? $sample['source'] : $sample['source']['$ref'];
            }
            if ($filename === 'openapi-sdk.yaml' && !isset($samples[$id])) {
                throw new RuntimeException("$id: missing Go example");
            }
        }
    }
    ksort($samples);
    return $samples;
}

$refs = goSamples('openapi-sdk.yaml', false);
$fern = goSamples('openapi-fern.yaml', true);
if (!$refs || $refs !== goSamples('openapi-raw.yaml', false) || array_keys($refs) !== array_keys($fern)) {
    throw new RuntimeException('Go example coverage differs between raw, public SDK and Fern specs');
}
foreach ($refs as $id => $ref) {
    $file = basename($ref);
    $source = file_get_contents($ref);
    if (!$source || $ref !== 'examples/' . ucfirst($id) . 'Example.go'
        || rtrim($source) !== rtrim($fern[$id])
        || file_get_contents("sandbox/go/src/$file") !== $source
        || file_get_contents("sdks/go/examples/$file") !== "//go:build ignore\n\n" . $source
    ) {
        throw new RuntimeException("$id: inconsistent Go example $file");
    }
}
$files = array_map('basename', $refs);
// Webhooks are delivered to the application and have no outgoing operation.
$callback = 'EventCallbackExample.go';
$source = file_get_contents("examples/$callback");
if (!$source || file_get_contents("sandbox/go/src/$callback") !== $source
    || file_get_contents("sdks/go/examples/$callback") !== "//go:build ignore\n\n" . $source) {
    throw new RuntimeException('Inconsistent callback example');
}
$files[] = $callback;
sort($files);
foreach (['examples', 'sandbox/go/src', 'sdks/go/examples'] as $dir) {
    if ($files !== array_map('basename', glob("$dir/*Example.go"))) {
        throw new RuntimeException("Unexpected Go example inventory in $dir");
    }
}
echo 'Verified ' . count($refs) . " Go examples\n";
