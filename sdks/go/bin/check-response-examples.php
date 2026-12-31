<?php

declare(strict_types=1);

use Symfony\Component\Yaml\Yaml;

require __DIR__ . '/../../../vendor/autoload.php';

// Exercise the SDK's actual decoders. Preserve the distinction between {} and [].
$spec = Yaml::parseFile(__DIR__ . '/../../../openapi-fern.yaml', Yaml::PARSE_OBJECT_FOR_MAP);
$models = [];
foreach (glob(__DIR__ . '/../model_*.go') as $path) {
    preg_match_all('/^type (\w+) struct/m', file_get_contents($path), $matches);
    foreach ($matches[1] as $model) {
        $models[strtolower($model)] = $model;
    }
}
$tests = [];
foreach ($spec->paths as $path) {
    foreach ($path as $operation) {
        if (!in_array('Go', array_column($operation->{'x-codeSamples'} ?? [], 'lang'), true)) {
            continue;
        }
        foreach ($operation->responses as $status => $response) {
            $json = $response->content->{'application/json'} ?? null;
            if (substr((string) $status, 0, 1) !== '2' || !$json) {
                continue;
            }
            foreach ($json->examples ?? [] as $name => $example) {
                $label = "{$operation->operationId}/$status/$name";
                if (isset($example->{'$ref'})) {
                    $example = $spec->components->examples->{basename($example->{'$ref'})} ?? null;
                }
                $model = $models[strtolower(basename($json->schema->{'$ref'} ?? ''))] ?? null;
                if (!$model || !isset($example->value)) {
                    throw new RuntimeException("Unresolved response example: $label");
                }
                $literal = json_encode(json_encode($example->value, JSON_THROW_ON_ERROR | JSON_UNESCAPED_UNICODE), JSON_THROW_ON_ERROR | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
                $tests[] = sprintf('if err := json.Unmarshal([]byte(%s), new(%s)); err != nil { t.Errorf("%%s: %%v", %s, err) }',
                    $literal, $model, json_encode($label, JSON_UNESCAPED_SLASHES));
            }
        }
    }
}
if (!$tests) {
    throw new RuntimeException('No Go JSON success examples found');
}
$code = "package dropboxsign\nimport (\"encoding/json\"; \"testing\")\nfunc TestFernExamples(t *testing.T) {\n";
$code .= implode("\n", $tests) . "\n}\n";
if (file_put_contents(__DIR__ . '/../fern_examples_generated_test.go', $code) === false) {
    throw new RuntimeException('Could not stage Fern example checks');
}
echo 'Checking ' . count($tests) . " Fern JSON success examples\n";
