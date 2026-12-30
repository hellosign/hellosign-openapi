<?php

use Symfony\Component\Yaml\Yaml;
// Parse maps as objects to catch changes such as {} becoming [] on round trip.
$source = Yaml::parseFile($argv[1], Yaml::PARSE_OBJECT_FOR_MAP);
$overlay = Yaml::parseFile($argv[2], Yaml::PARSE_OBJECT_FOR_MAP);
$count = $puts = 0;
foreach ($source->paths as $url => $path) {
    foreach ($path as $method => $operation) {
        $content = $operation->requestBody->content ?? null;
        $expected = null;
        if (isset($content->{'application/json'}, $content->{'multipart/form-data'})) {
            ++$count;
            $puts += $method === 'put' ? 1 : 0;
            $ref = $content->{'multipart/form-data'}->schema->{'$ref'};
            foreach ($source->components->schemas->{basename($ref)}->properties as $name => $field) {
                if (($field->format ?? $field->items->format ?? '') === 'binary') {
                    $expected = (object) [
                        'wireName' => $name,
                        'goField' => str_replace(' ', '', ucwords(str_replace('_', ' ', $name))),
                        'array' => $field->type === 'array',
                    ];
                }
            }
        }
        $op = $overlay->paths->{$url}->{$method};
        if (($op->{'x-sign-go-upload'} ?? null) != $expected) {
            throw new RuntimeException($operation->operationId . ': upload configuration mismatch');
        }
        unset($op->{'x-sign-go-upload'});
    }
}
foreach ($source->components->schemas as $name => $schema) {
    if (in_array($name, ['AccountSettingsUpdateRequest', 'TeamSettingsUpdateRequest'], true)) {
        foreach (['set', 'lock'] as $key) {
            if (isset($schema->properties->{$key}->additionalProperties)) {
                unset($schema->properties->{$key}->properties);
            }
        }
    }
    if (!isset($schema->discriminator)) {
        continue;
    }
    unset($overlay->components->schemas->{$name}->{'x-sign-union'});
    foreach ($schema->discriminator->mapping as $ref) {
        $child = basename($ref);
        $overlay->components->schemas->{$child} = $source->components->schemas->{$child};
    }
}
if (!$count || json_encode($source, JSON_THROW_ON_ERROR) !== json_encode($overlay, JSON_THROW_ON_ERROR)) {
    throw new RuntimeException('Unexpected Go overlay changes');
}
echo "Verified $count dual-format operations ($puts PUT)\n";
