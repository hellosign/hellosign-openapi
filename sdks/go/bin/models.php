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

            $variants[] = ['tag' => $tag, 'model' => $model];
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

        $schemas[$name]['x-sign-union'] = ['variants' => $variants];
    }
}
