<?php

declare(strict_types=1);

use Hello\OpenApi\RawFile;
use Symfony\Component\Yaml\Yaml;

require __DIR__ . '/../../../vendor/autoload.php';

function resolveSchema(array $schema, array $schemas, string $id): array
{
    $seen = [];
    while (isset($schema['$ref'])) {
        $ref = $schema['$ref'];
        $name = basename($ref);
        if ($ref !== '#/components/schemas/' . $name || isset($seen[$name]) || !isset($schemas[$name])) {
            throw new RuntimeException("$id: invalid schema reference $ref");
        }
        $seen[$name] = true;
        $schema = $schemas[$name];
    }
    return $schema;
}

function uploadShape(array $schema, array $schemas, string $id): ?array
{
    $fields = ['files' => 'Files', 'file' => 'File', 'signer_file' => 'SignerFile', 'custom_logo_file' => 'CustomLogoFile'];
    $schema = resolveSchema($schema, $schemas, $id);
    if (!isset($schema['properties'])) {
        throw new RuntimeException("$id: expected request object");
    }
    $upload = null;
    foreach ($schema['properties'] as $name => $property) {
        $property = resolveSchema($property, $schemas, $id);
        $array = ($property['type'] ?? null) === 'array';
        $type = $array ? resolveSchema($property['items'] ?? [], $schemas, $id) : $property;
        if (($type['format'] ?? null) !== 'binary') {
            continue;
        }
        if ($upload || !isset($fields[$name]) || ($name === 'files') !== $array || ($type['type'] ?? null) !== 'string') {
            throw new RuntimeException("$id: unknown or ambiguous upload $name");
        }
        $upload = ['wireName' => $name, 'goField' => $fields[$name], 'array' => $array];
    }
    return $upload;
}

function stageUploads(array &$data): void
{
    $schemas = $data['components']['schemas'];
    foreach ($data['paths'] as &$path) {
        foreach ($path as &$operation) {
            $body = $operation['requestBody']['content'] ?? [];
            if (!isset($body['application/json'], $body['multipart/form-data'])) {
                continue;
            }
            $id = $operation['operationId'];
            $json = uploadShape($body['application/json']['schema'] ?? [], $schemas, $id);
            $form = uploadShape($body['multipart/form-data']['schema'] ?? [], $schemas, $id);
            if ($json !== $form) {
                throw new RuntimeException("$id: inconsistent upload schemas");
            }
            if ($json) {
                $operation['x-sign-go-upload'] = $json;
            }
        }
    }
}

$raw = new RawFile($argv[1]);
$data = $raw->getData();
require __DIR__ . "/test-uploads.php";
require __DIR__ . '/models.php';
stageModels($data);
stageUploads($data);
$raw->setData($data);
$raw->saveFile($argv[2]);
require __DIR__ . '/check-overlay.php';
