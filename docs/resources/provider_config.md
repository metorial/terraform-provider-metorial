---
page_title: "metorial_provider_config Resource"
subcategory: "Providers"
description: |-
  A provider config is a set of configuration values for a provider. It holds values directly or references a config vault.
---


# metorial_provider_config

A provider config is a set of configuration values for a provider. It holds values directly or references a config vault.

## Example Usage

```terraform
resource "metorial_provider_config" "postgres" {
  provider_id = "postgres"
  name        = "Analytics"
  value       = { host = "db.acme.com", database = "analytics" }
}
```

## Schema

### Required

- `provider_id` (String) ID or slug of the provider to create the config for. **Changing it replaces the resource.**
- `value` (Any) Provider-specific configuration values.

### Optional

- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data to identify or organize the provider config. Replaces existing metadata.
- `name` (String) Display name.
- `tool_filters` (List of Object) Limits which tools the provider can call. Omitted allows all tools. (see [below](#nestedatt--tool_filters))

### Read-Only

- `id` (String) Unique ID.

<a id="nestedatt--tool_filters"></a>
### Nested Schema for `tool_filters`

### Required

- `type` (String) One of `tool_keys`, `tool_categories`, `tool_regex`, `resource_regex`, `resource_uris`, `prompt_keys`, `prompt_regex`.

### Optional

- `keys` (List of String) 
- `pattern` (String) 
- `uris` (List of String) 

## Import

```terraform
import {
  to = metorial_provider_config.example
  id = "<id>"
}
```
