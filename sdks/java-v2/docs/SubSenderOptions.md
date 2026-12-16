

# SubSenderOptions

Controls which signer experience settings the sender can change and sets defaults for the signing experience. Omitted values inherit saved settings where available.

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| `signerExperienceControl` | [```SignerExperienceControlEnum```](#SignerExperienceControlEnum) |  Use `editable` to show the controls and let the sender change the settings, `readonly` to show the controls without allowing changes, or `hidden` to hide the controls while applying the configured settings. When omitted, the control mode inherits the saved setting. If there is no saved setting, the controls are editable for drafts without templates and read-only for drafts with templates, subject to existing visibility restrictions. Conflicting control modes across templates use `readonly` and return a warning.  |  |
| `signerExperience` | [```SubSignerExperience```](SubSignerExperience.md) |  Default settings for the signing experience. Each omitted setting inherits the saved template or draft setting where available. For a draft that combines templates, form view must be supported by all templates. If they support form view but have different defaults and you omit `form_view`, the signer starts with form view off and may turn it on. The response includes a warning.  |  |



## Enum: SignerExperienceControlEnum

| Name | Value |
---- | -----
| EDITABLE | &quot;editable&quot; |
| READONLY | &quot;readonly&quot; |
| HIDDEN | &quot;hidden&quot; |



