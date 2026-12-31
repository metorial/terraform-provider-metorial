---
page_title: "metorial_magic_mcp_endpoint Resource"
subcategory: "Magic MCP"
description: |-
  A magic MCP endpoint is one connection URL that routes to several members, each a magic MCP server the endpoint exposes tools from.
---


# metorial_magic_mcp_endpoint

A magic MCP endpoint is one connection URL that routes to several members, each a magic MCP server the endpoint exposes tools from.

## Example Usage

```terraform
resource "metorial_magic_mcp_endpoint" "engineering" {
  name = "Engineering"

  members = [
    { magic_mcp_server_id = metorial_magic_mcp_server.github.id },
    {
      magic_mcp_server_id = metorial_magic_mcp_server.linear.id
      tool_filters        = [{ type = "tool_keys", keys = ["list_issues", "get_issue"] }]
    }
  ]

  skill_selection = {
    type            = "selected"
    skill_group_ids = [metorial_skill_group.engineering.id]
  }
}
```

## Schema

### Optional

- `description` (String) Free-text description.
- `enable_skill_editing` (Boolean) Expose skill editing tools on this endpoint so the connecting consumer can read and edit the skills they have access to. Only connections authenticated with a magic MCP token bound to a single consumer get the tools; connections using a publishable key do not. Requires skills to be enabled for the instance and consumer skill editing to be allowed for the project. The tools disappear if either is turned off later.
- `enable_skill_resources` (Boolean) Serve skills on this endpoint over MCP (the skills extension: skill:// resources, skills/list and skills/get) so the connecting consumer can read the skills they have access to. Only connections authenticated with a magic MCP token bound to a single consumer get the skills. Requires skills to be enabled for the instance.
- `members` (Set of Object) What the endpoint routes to. Defaults to `[]`. (see [below](#nestedatt--members))
- `metadata` (Map of String) Custom data to identify or organize the endpoint. Replaces existing metadata.
- `name` (String) Display name.
- `skill_selection` (Object) Which skills the endpoint exposes, both as skill resources and through the skill editing tools. Defaults to all skills the consumer has access to. A `selected` selection on a consumer-owned endpoint requires the project to allow skill selection. (see [below](#nestedatt--skill_selection))

### Read-Only

- `id` (String) Unique ID.
- `slug` (String) URL-safe name, unique within the instance.
- `url` (String) Connection URL for the endpoint.

<a id="nestedatt--members"></a>
### Nested Schema for `members`

### Required

- `magic_mcp_server_id` (String) Server to route to. Refers to [`metorial_magic_mcp_server`](magic_mcp_server.md).

### Optional

- `tool_filters` (List of Object) Limits which tools the provider can call. Omitted allows all tools. (see [below](#nestedatt--members--tool_filters))

<a id="nestedatt--members--tool_filters"></a>
### Nested Schema for `members.tool_filters`

### Required

- `type` (String) One of `tool_keys`, `tool_categories`, `tool_regex`, `resource_regex`, `resource_uris`, `prompt_keys`, `prompt_regex`.

### Optional

- `keys` (List of String) 
- `pattern` (String) 
- `uris` (List of String) 

<a id="nestedatt--skill_selection"></a>
### Nested Schema for `skill_selection`

### Required

- `type` (String) Expose every skill the consumer has access to. One of `all`, `selected`.

### Optional

- `skill_group_ids` (Set of String) IDs of the skill groups to expose. Membership is resolved on every request. Refers to [`metorial_skill_group`](skill_group.md).
- `skill_ids` (Set of String) IDs of the skills to expose. Refers to [`metorial_skill`](skill.md).

## Import

```terraform
import {
  to = metorial_magic_mcp_endpoint.example
  id = "<id>"
}
```
