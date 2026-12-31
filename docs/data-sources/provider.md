---
page_title: "metorial_provider Data Source"
subcategory: "Providers"
description: |-
  A provider that was set up elsewhere, for example in the dashboard.
---


# metorial_provider

A provider that was set up elsewhere, for example in the dashboard.

Found by `id` or `name`. Exactly one of them is needed, and it has to match exactly one.

## Example Usage

```terraform
data "metorial_provider" "example" {
  id = "itg_0123456789"
}
```

## Schema

### Optional

- `id` (String) Unique ID.
- `name` (String) Display name.

### Read-Only

- `auth_credentials_id` (String) Credentials it signs people in with. Left out, the default ones are used, if there are any.
- `auth_method` (String) Key of the auth method, such as `oauth`. Left out, one that fits is used.
- `config_id` (String) Config it runs with.
- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data, to identify or organize it.
- `provider_id` (String) ID or slug of the provider, such as `github`, or `provider_id` of a `metorial_custom_provider`.
- `tool_filters` (List of Object) Limits which tools the provider can call. Omitted allows all tools. (see [below](#nestedatt--tool_filters))
- `version_id` (String) Version of the provider to stay on. Left out, it follows the current one.

<a id="nestedatt--tool_filters"></a>
### Nested Schema for `tool_filters`

### Read-Only

- `keys` (List of String) 
- `pattern` (String) 
- `type` (String) 
- `uris` (List of String) 
