---
page_title: "metorial_custom_provider Resource"
subcategory: "Providers"
description: |-
  A provider of your own: a remote MCP server or a function. Set it up with `metorial_provider` to use it.
---


# metorial_custom_provider

A provider of your own: a remote MCP server or a function. Set it up with `metorial_provider` to use it.

## Example Usage

```terraform
# A remote MCP server

resource "metorial_custom_provider" "crm" {
  name   = "Acme CRM"
  remote = { url = "https://mcp.acme.com", protocol = "streamable_http" }
}

resource "metorial_provider" "crm" {
  provider_id = metorial_custom_provider.crm.provider_id
  name        = "Acme CRM"
}

# A function

variable "billing_api_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "metorial_custom_provider" "billing" {
  name = "Billing"
  function = {
    runtime     = { identifier = "nodejs", version = "24.x" }
    source_dir  = "./billing-mcp"
    env         = { API_KEY = var.billing_api_key } # never in state
    env_version = 1                                 # raise it to send new values
  }
}
```

## Schema

Set exactly one of: `function.repository.repository_id`, `function.repository.url`.

Set exactly one of: `function.source_dir`, `function.repository`.

Set exactly one of: `remote`, `function`.

### Required

- `name` (String) Display name for the custom provider.

### Optional

- `description` (String) Free-text description.
- `function` (Object) The API doesn't return it, so changes from outside aren't noticed. (see [below](#nestedatt--function))
- `metadata` (Map of String) Custom data to identify or organize the custom provider.
- `remote` (Object) Connect to a remote MCP server. (see [below](#nestedatt--remote))

### Read-Only

- `id` (String) Unique ID.
- `provider_id` (String) Unique ID.

<a id="nestedatt--function"></a>
### Nested Schema for `function`

### Required

- `runtime` (Object) Runtime the function runs on. (see [below](#nestedatt--function--runtime))

### Optional

- `env` (Map of String) Environment variables available to the function. Defaults to none. A new version doesn’t take over those of earlier versions. Write-only: it is never in the plan or the state. Raise `env_version` to send it again.
- `env_version` (Number) Raise it to send a new `env`. Metorial never returns the value, so a change of it alone isn't noticed. The API doesn't return it, so changes from outside aren't noticed.
- `repository` (Object) Repository the function code is deployed from. The API doesn't return it, so changes from outside aren't noticed. (see [below](#nestedatt--function--repository))
- `source_dir` (String) Source files to deploy. The API doesn't return it, so changes from outside aren't noticed.

### Read-Only

- `source_hash` (String) Hash of the files, so that a changed file shows up in the plan.

<a id="nestedatt--function--runtime"></a>
### Nested Schema for `function.runtime`

### Required

- `identifier` (String) Node.js runtime. One of `nodejs`.
- `version` (String) Node.js version. One of `24.x`, `22.x`.

<a id="nestedatt--function--repository"></a>
### Nested Schema for `function.repository`

### Required

- `branch` (String) Branch to deploy.

### Optional

- `path` (String) Subdirectory of the branch to deploy.
- `repository_id` (String) Linked SCM repository to deploy, by ID.
- `url` (String) URL of the Git repository to deploy.

<a id="nestedatt--remote"></a>
### Nested Schema for `remote`

### Required

- `protocol` (String) MCP transport to use: `sse` (HTTP+SSE, 2024-11-05), `streamable_http` (session-based Streamable HTTP, 2025-03-26 to 2025-11-25), or `stateless` (sessionless Streamable HTTP, 2026-07-28). One of `sse`, `streamable_http`, `stateless`.
- `url` (String) URL of the remote MCP server. **Changing the host replaces the resource.**

### Optional

- `oauth_config` (Any) OAuth endpoints of the remote server, as `authorization_endpoint` and `token_endpoint` with an optional `issuer`, `userinfo_endpoint` and `registration_endpoint`. Omit to keep the current value. `null` discovers them from the server.

## Import

```terraform
import {
  to = metorial_custom_provider.example
  id = "<id>"
}
```
