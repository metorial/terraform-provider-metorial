---
page_title: "metorial_portal_access Resource"
subcategory: "Portals"
description: |-
  Gives a consumer group access to one thing in a portal, such as a connector or a skill.
---


# metorial_portal_access

Gives a consumer group access to one thing in a portal, such as a connector or a skill.

## Example Usage

```terraform
resource "metorial_portal_access" "github" {
  portal_id         = metorial_portal.main.id
  consumer_group_id = metorial_consumer_group.engineering.id
  connector_id      = metorial_connector.github.id
}

resource "metorial_portal_access" "skills" {
  portal_id         = metorial_portal.main.id
  consumer_group_id = metorial_consumer_group.engineering.id
  skill_group_id    = metorial_skill_group.engineering.id
  permission        = "write"
}
```

## Schema

Set exactly one of: `connector_id`, `magic_mcp_server_id`, `skill_id`, `skill_template_id`, `skill_group_id`, `skill_marketplace_id`, `skill_marketplace_id` with `skill_plugin_id`.

### Required

- `consumer_group_id` (String) Consumer group the rule grants access to. Refers to [`metorial_consumer_group`](consumer_group.md). **Changing it replaces the resource.**
- `portal_id` (String) ID of the portal it belongs to. Refers to [`metorial_portal`](portal.md). **Changing it replaces the resource.**

### Optional

- `connector_id` (String) Connector the group gets access to. Refers to [`metorial_connector`](connector.md). **Changing it replaces the resource.**
- `description` (String) Free-text description.
- `magic_mcp_server_id` (String) Magic MCP server the rule grants access to. Refers to [`metorial_magic_mcp_server`](magic_mcp_server.md). **Changing it replaces the resource.**
- `name` (String) Display name.
- `permission` (String) What the group can do with the skill. One of `read`, `write`, `manage`.
- `readme` (String) Longer guide shown to consumers.
- `skill_group_id` (String) Skill group the rule grants access to. Refers to [`metorial_skill_group`](skill_group.md). **Changing it replaces the resource.**
- `skill_id` (String) Skill the rule grants access to. Refers to [`metorial_skill`](skill.md). **Changing it replaces the resource.**
- `skill_marketplace_id` (String) Skill marketplace the rule grants access to. Refers to [`metorial_skill_marketplace`](skill_marketplace.md). **Changing it replaces the resource.**
- `skill_plugin_id` (String) Skill plugin the rule grants access to. Refers to [`metorial_skill_plugin`](skill_plugin.md). **Changing it replaces the resource.**
- `skill_template_id` (String) Skill template the rule grants access to. **Changing it replaces the resource.**

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_portal_access.example
  id = "<portal_id>/<id>"
}
```
