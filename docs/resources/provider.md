---
page_title: "metorial_provider Resource"
subcategory: "Providers"
description: |-
  How a provider is set up: which one, and with which credentials, config and tools. Connectors offer it to people.
---


# metorial_provider

How a provider is set up: which one, and with which credentials, config and tools. Connectors offer it to people.

People's accounts belong to it. **Replacing it disconnects everybody**, so use `prevent_destroy` in production.

!> Replacing it disconnects everybody who connected an account.

## Example Usage

```terraform
resource "metorial_provider" "github" {
  provider_id = "github" # slug or ID
  name        = "GitHub"
  auth_method = "oauth"

  tool_filters = [
    { type = "tool_regex", pattern = "^(get|list|search)_" }
  ]

  lifecycle {
    prevent_destroy = true # replacing it disconnects everybody
  }
}
```

## Schema

### Required

- `name` (String) Display name.
- `provider_id` (String) ID or slug of the provider, such as `github`, or `provider_id` of a `metorial_custom_provider`. **Changing it replaces the resource.**

### Optional

- `auth_credentials_id` (String) Credentials it signs people in with. Left out, the default ones are used, if there are any. Refers to [`metorial_provider_auth_credentials`](provider_auth_credentials.md).
- `auth_method` (String) Key of the auth method, such as `oauth`. Left out, one that fits is used.
- `config_id` (String) Config it runs with. Refers to [`metorial_provider_config`](provider_config.md).
- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data, to identify or organize it.
- `tool_filters` (List of Object) Limits which tools the provider can call. Omitted allows all tools. (see [below](#nestedatt--tool_filters))
- `version_id` (String) Version of the provider to stay on. Left out, it follows the current one.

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
  to = metorial_provider.example
  id = "<id>"
}
```
