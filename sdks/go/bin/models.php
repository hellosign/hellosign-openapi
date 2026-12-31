<?php

declare(strict_types=1);

/**
 * In Go a struct embedding Base is not assignable to []Base. Give each
 * concrete variant the complete wire shape and generate a tagged union
 * for the original base, leaving all references to it intact.
 */
function stageModels(array &$data): void
{
    $schemas = &$data['components']['schemas'];
    // The testing spec expands hidden setting names alongside additionalProperties.
    // Preserve the open public map types for the same wire values in both builds.
    foreach (['AccountSettingsUpdateRequest', 'TeamSettingsUpdateRequest'] as $request) {
        foreach (['set', 'lock'] as $key) {
            if (isset($schemas[$request]['properties'][$key]['additionalProperties'])) {
                unset($schemas[$request]['properties'][$key]['properties']);
            }
        }
    }

    // Keep documented settings required, but allow new server-side settings.
    foreach (['AccountSettingsResponseSettings', 'TeamSettingsResponseSettings'] as $settings) {
        $schemas[$settings]['additionalProperties'] = true;
    }

    // Slices and maps have no generated Nullable wrapper. Preserve an explicit
    // null in response containers, including metadata sent as null by Sign.
    $markNullContainers = static function (array &$model): void {
        foreach ($model['properties'] ?? [] as $key => $field) {
            if (!in_array($key, $model['required'] ?? [], true)
                && (($key === 'metadata' && ($field['type'] ?? '') === 'object')
                    || (($field['type'] ?? '') === 'array' && !empty($field['nullable'])))
            ) {
                $model['properties'][$key]['x-sign-preserve-null'] = true;
            }
        }
    };
    foreach ($schemas as $name => $model) {
        if (strpos($name, 'Response') === false) {
            continue;
        }
        $markNullContainers($schemas[$name]);
        foreach (array_keys($model['allOf'] ?? []) as $index) {
            $markNullContainers($schemas[$name]['allOf'][$index]);
        }
    }

    // Testing-only webhook payloads discriminate on a nested property.
    $events = [];
    foreach ($schemas['EventCallbackPayload']['oneOf'] ?? [] as $choice) {
        $model = basename($choice['$ref']);
        $tags = $schemas[$model]['properties']['event']['allOf'][1]['properties']['event_type']['enum'] ?? [];
        if (count($tags) !== 1 || isset($events[$tags[0]])) {
            throw new RuntimeException("Missing or ambiguous callback type on {$model}");
        }
        $events[$tags[0]] = ['tag' => $tags[0], 'model' => $model];
    }
    if ($events) {
        $schemas['EventCallbackPayload']['x-sign-callback'] = ['events' => array_values($events)];
    }

    foreach ($schemas as $name => $base) {
        if (!isset($base['discriminator'])) {
            continue;
        }

        $discriminator = $base['discriminator'];
        if ($discriminator['propertyName'] !== 'type' || empty($discriminator['mapping'])) {
            throw new RuntimeException("Unsupported discriminator on {$name}");
        }

        $variants = [];
        foreach ($discriminator['mapping'] as $tag => $ref) {
            $model = basename($ref);
            $child = $schemas[$model] ?? [];
            $parts = $child['allOf'] ?? [];
            if (count($parts) !== 2
                || ($parts[0]['$ref'] ?? null) !== "#/components/schemas/{$name}"
                || !isset($parts[1]['properties']['type'])
            ) {
                throw new RuntimeException("Unsupported variant {$model} of {$name}");
            }

            $variants[] = [
                'tag' => $tag,
                'model' => $model,
                'senderDate' => $tag === 'date_signed' && in_array($name, [
                    'SignatureRequestResponseDataBase', 'TemplateResponseDocumentStaticFieldBase',
                ], true),
            ];
            unset($child['allOf']);
            $child['type'] = 'object';
            $child['properties'] = array_replace($base['properties'], $parts[1]['properties']);
            $required = array_merge($base['required'] ?? [], $child['required'] ?? [], $parts[1]['required'] ?? []);
            // A few schemas list a requirement for a property they do not define.
            $required = array_intersect(array_unique($required), array_keys($child['properties']));
            if ($required) {
                $child['required'] = array_values($required);
            }
            $schemas[$model] = $child;
        }

        $schemas[$name]['x-sign-union'] = ['variants' => $variants, 'response' => strpos($name, 'Response') !== false];
    }
}
