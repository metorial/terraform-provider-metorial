---
page_title: "metorial_magic_mcp_group Resource"
subcategory: "Magic MCP"
description: |-
  A magic MCP group is a set of magic MCP servers that a token can be scoped to.
---


# metorial_magic_mcp_group

A magic MCP group is a set of magic MCP servers that a token can be scoped to.

## Example Usage

```terraform
resource "metorial_magic_mcp_group" "internal" {
  name                 = "Internal"
  magic_mcp_server_ids = [metorial_magic_mcp_server.github.id]
}
```

## Schema

### Required

- `name` (String) Display name.

### Optional

- `description` (String) Free-text description.
- `magic_mcp_server_ids` (Set of String) Servers to add to the group. Refers to [`metorial_magic_mcp_server`](magic_mcp_server.md). Defaults to `[]`.
- `metadata` (Map of String) Custom data to identify or organize the group. Replaces existing metadata.

### Read-Only

- `id` (String) Unique ID.
- `slug` (String) URL-safe name, unique within the instance.

## Import

```terraform
import {
  to = metorial_magic_mcp_group.example
  id = "<id>"
}
```
