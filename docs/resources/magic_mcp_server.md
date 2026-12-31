---
page_title: "metorial_magic_mcp_server Resource"
subcategory: "Magic MCP"
description: |-
  A magic MCP server is a stable MCP entrypoint with its own providers and tool filters. Servers can be grouped and bound to tokens, or combined behind an endpoint.
---


# metorial_magic_mcp_server

A magic MCP server is a stable MCP entrypoint with its own providers and tool filters. Servers can be grouped and bound to tokens, or combined behind an endpoint.

The server doesn't run the connector's flow: middleware and audiences don't apply to it.

## Example Usage

```terraform
resource "metorial_magic_mcp_server" "github" {
  name         = "GitHub"
  connector_id = metorial_connector.github.id
}
```

## Schema

### Required

- `connector_id` (String) Connector to make the server from. The server uses one of its providers. To use several, make a server for each and combine them in a `metorial_magic_mcp_endpoint`. Refers to [`metorial_connector`](connector.md). **Changing it replaces the resource.**

### Optional

- `auth_config_id` (String) Account the server signs in with. Removing it from the config keeps the account that is set. Refers to [`metorial_provider_auth_config`](provider_auth_config.md).
- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data to identify or organize the server. Replaces existing metadata.
- `name` (String) Display name.
- `provider_setup_id` (String) Which `metorial_provider` setup of the connector it uses. Defaults to the first one. Refers to [`metorial_provider`](provider.md). **Changing it replaces the resource.**

### Read-Only

- `endpoints` (List of Object) Connection targets for the server. (see [below](#nestedatt--endpoints))
- `id` (String) Unique ID.

<a id="nestedatt--endpoints"></a>
### Nested Schema for `endpoints`

### Read-Only

- `alias` (String) Connection slug for the server.
- `id` (String) Unique ID.
- `url` (String) Connection URL for the server.

## Import

```terraform
import {
  to = metorial_magic_mcp_server.example
  id = "<id>"
}
```
