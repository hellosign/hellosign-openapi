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
    if (in_array($name, ['AccountSettingsResponseSettings', 'TeamSettingsResponseSettings'], true)) {
        $schema->additionalProperties = true;
    }
    if (strpos($name, 'Response') !== false) {
        foreach (array_merge([$schema], $schema->allOf ?? []) as $part) {
            foreach ($part->properties ?? [] as $key => $field) {
                if (!in_array($key, $part->required ?? [], true)
                    && (($key === 'metadata' && ($field->type ?? '') === 'object')
                        || (($field->type ?? '') === 'array' && !empty($field->nullable)))
                ) {
                    $field->{'x-sign-preserve-null'} = true;
                }
            }
        }
    }
    if ($name === 'EventCallbackPayload') {
        $events = [];
        foreach ($schema->oneOf as $choice) {
            $model = basename($choice->{'$ref'});
            $event = $source->components->schemas->{$model}->properties->event;
            $events[] = (object) ['tag' => $event->allOf[1]->properties->event_type->enum[0], 'model' => $model];
        }
        $schema->{'x-sign-callback'} = (object) ['events' => $events];
    }
    if (!isset($schema->discriminator)) {
        continue;
    }

    $variants = [];
    foreach ($schema->discriminator->mapping as $tag => $ref) {
        $child = basename($ref);
        $variants[] = (object) [
            'tag' => $tag,
            'model' => $child,
            'senderDate' => $tag === 'date_signed' && in_array($name, [
                'SignatureRequestResponseDataBase', 'TemplateResponseDocumentStaticFieldBase',
            ], true),
        ];
        // Reconstruct the expected child from the source alone. Keep object
        // properties as objects so empty maps cannot compare equal to lists.
        $expected = $source->components->schemas->{$child};
        $extra = $expected->allOf[1];
        unset($expected->allOf);
        $expected->type = 'object';
        $expected->properties = clone $schema->properties;
        foreach ($extra->properties as $key => $field) {
            $expected->properties->{$key} = $field;
        }
        $required = [];
        foreach ([$schema, $expected, $extra] as $part) {
            foreach ($part->required ?? [] as $key) {
                if (property_exists($expected->properties, $key)) {
                    $required[$key] = true;
                }
            }
        }
        if ($required) {
            $expected->required = array_keys($required);
        }
        if (json_encode($expected, JSON_THROW_ON_ERROR) !== json_encode($overlay->components->schemas->{$child} ?? null, JSON_THROW_ON_ERROR)) {
            throw new RuntimeException("Unexpected flattened schema for {$child}");
        }
    }
    $schema->{'x-sign-union'} = (object) ['variants' => $variants, 'response' => strpos($name, 'Response') !== false];
}
if (!$count || json_encode($source, JSON_THROW_ON_ERROR) !== json_encode($overlay, JSON_THROW_ON_ERROR)) {
    throw new RuntimeException('Unexpected Go overlay changes');
}
echo "Verified $count dual-format operations ($puts PUT)\n";
