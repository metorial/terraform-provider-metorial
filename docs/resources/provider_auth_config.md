---
page_title: "metorial_provider_auth_config Resource"
subcategory: "Providers"
description: |-
  An account at a provider, such as an API key that a team shares.
---


# metorial_provider_auth_config

An account at a provider, such as an API key that a team shares.

## Example Usage

```terraform
variable "linear_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "metorial_provider_auth_config" "linear" {
  provider_id   = "linear"
  auth_method   = "api_key"
  name          = "Acme Linear"
  value         = { token = var.linear_token } # never in state
  value_version = 1                            # raise it to send a new token
}
```

## Schema

### Required

- `auth_method` (String) Key of the auth method, such as `api_key`. **Changing it replaces the resource.**
- `provider_id` (String) ID or slug of the provider the account belongs to. **Changing it replaces the resource.**
- `value` (Any) Tokens and other fields that the auth method asks for. Write-only: it is never in the plan or the state. Raise `value_version` to send it again.

### Optional

- `auth_credentials_id` (String) OAuth credentials from which matching auth input fields are inherited when omitted from `value`. Refers to [`metorial_provider_auth_credentials`](provider_auth_credentials.md). **Changing it replaces the resource.**
- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data to identify or organize the provider auth config. Replaces existing metadata.
- `name` (String) Display name.
- `tool_filters` (List of Object) Limits which tools the provider can call. Omitted allows all tools. (see [below](#nestedatt--tool_filters))
- `value_version` (Number) Raise it to send a new `value`. Metorial never returns the value, so a change of it alone isn't noticed. The API doesn't return it, so changes from outside aren't noticed.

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
  to = metorial_provider_auth_config.example
  id = "<id>"
}
```
