<?php

declare(strict_types=1);

// Guard cases absent from today's public specification.
$binary = ['type' => 'string', 'format' => 'binary'];
$plain = ['properties' => ['name' => ['type' => 'string']]];
$file = ['properties' => ['file' => $binary]];
foreach ([
    [$plain, $plain, false],
    [$file, $plain, true],
    [['properties' => ['unknown' => $binary]], $plain, true],
    [['properties' => ['files' => $binary]], $plain, true],
    [['properties' => ['file' => $binary, 'signer_file' => $binary]], $plain, true],
] as [$jsonSchema, $formSchema, $invalid]) {
    $fixture = [
        'components' => ['schemas' => []],
        'paths' => ['/example' => ['put' => [
            'operationId' => 'examplePut',
            'requestBody' => ['content' => [
                'application/json' => ['schema' => $jsonSchema],
                'multipart/form-data' => ['schema' => $formSchema],
            ]],
        ]]],
    ];
    $before = $fixture;
    try {
        stageUploads($fixture);
    } catch (RuntimeException $e) {
        if (!$invalid || strpos($e->getMessage(), 'examplePut') === false) {
            throw $e;
        }
        continue;
    }
    if ($invalid || $before !== $fixture) {
        throw new RuntimeException('Failed upload schema checks for examplePut');
    }
}
