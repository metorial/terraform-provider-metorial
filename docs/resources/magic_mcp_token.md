---
page_title: "metorial_magic_mcp_token Resource"
subcategory: "Magic MCP"
description: |-
  A magic MCP token is a credential that authorizes access to magic MCP servers and endpoints.
---


# metorial_magic_mcp_token

A magic MCP token is a credential that authorizes access to magic MCP servers and endpoints.

The API returns the secret on every read, so **it is in the state**. Keep the state somewhere safe.

## Example Usage

```terraform
resource "metorial_magic_mcp_token" "ci" {
  name                = "CI"
  magic_mcp_server_id = metorial_magic_mcp_server.github.id
}

output "ci_token" {
  value     = metorial_magic_mcp_token.ci.secret
  sensitive = true
}
```

## Schema

Set at most one of: `magic_mcp_server_id`, `magic_mcp_endpoint_id`, `magic_mcp_group_ids`.

### Required

- `name` (String) Display name.

### Optional

- `description` (String) Free-text description.
- `magic_mcp_endpoint_id` (String) Endpoint to bind the token to. Refers to [`metorial_magic_mcp_endpoint`](magic_mcp_endpoint.md). **Changing it replaces the resource.**
- `magic_mcp_group_ids` (Set of String) Limits the token to the servers of these groups. Removing the last group makes a new token, because the old one would reach every server. Refers to [`metorial_magic_mcp_group`](magic_mcp_group.md). Defaults to `[]`. **Removing it replaces the resource.**
- `magic_mcp_server_id` (String) Server to bind the token to. Refers to [`metorial_magic_mcp_server`](magic_mcp_server.md). **Changing it replaces the resource.**
- `metadata` (Map of String) Custom data to identify or organize the token. Replaces existing metadata.

### Read-Only

- `id` (String) Unique ID.
- `secret` (String, Sensitive) Bearer token used against the connection API.

## Import

```terraform
import {
  to = metorial_magic_mcp_token.example
  id = "<id>"
}
```
