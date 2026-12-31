---
page_title: "metorial_provider_auth_credentials Resource"
subcategory: "Providers"
description: |-
  Provider auth credentials are an OAuth app registration used with a provider: a client ID, a client secret, and scopes.
---


# metorial_provider_auth_credentials

Provider auth credentials are an OAuth app registration used with a provider: a client ID, a client secret, and scopes.

## Example Usage

```terraform
variable "github_client_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "metorial_provider_auth_credentials" "github" {
  provider_id           = "github" # slug or ID
  auth_method           = "oauth"
  name                  = "Acme GitHub App"
  client_id             = "Iv1.0123456789abcdef"
  client_secret         = var.github_client_secret # never in state
  client_secret_version = 1                        # raise it to send a new secret
  scopes                = ["repo", "read:org"]
}
```

## Schema

### Required

- `client_id` (String) Client ID of your OAuth app. The API doesn't return it, so changes from outside aren't noticed.
- `client_secret` (String) Client secret of your OAuth app. Write-only: it is never in the plan or the state. Raise `client_secret_version` to send it again.
- `provider_id` (String) ID or slug of the provider to create credentials for. **Changing it replaces the resource.**

### Optional

- `auth_method` (String) ID or key of the OAuth auth method to link these credentials to. Auto-selected when the provider has a single OAuth method; required when the provider has multiple. **Changing it replaces the resource.**
- `client_secret_version` (Number) Raise it to send a new `client_secret`. Metorial never returns the value, so a change of it alone isn't noticed. The API doesn't return it, so changes from outside aren't noticed.
- `credentials_config` (Any) Non-sensitive OAuth app configuration values defined by the auth method credentials schema. The API doesn't return it, so changes from outside aren't noticed.
- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data to identify or organize the provider auth credentials. Replaces existing metadata.
- `name` (String) Display name.
- `scopes` (Set of String) OAuth scopes to request. Defaults to an empty list, which requests every scope the server lists for remote MCP servers.

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_provider_auth_credentials.example
  id = "<id>"
}
```
