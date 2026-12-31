---
page_title: "metorial_portal_listing Resource"
subcategory: "Portals"
description: |-
  A portal listing is the shared catalog entry for one connector, server, skill, or skill set on a portal. Access rules decide which consumer groups see it.
---


# metorial_portal_listing

A portal listing is the shared catalog entry for one connector, server, skill, or skill set on a portal. Access rules decide which consumer groups see it.

## Example Usage

```terraform
resource "metorial_portal_listing" "github" {
  portal_id       = metorial_portal.main.id
  connector_id    = metorial_connector.github.id
  is_discoverable = true # also shown to people without access, who can request it
}
```

## Schema

Set exactly one of: `connector_id`, `magic_mcp_server_id`, `skill_id`, `skill_template_id`, `skill_group_id`, `skill_marketplace_id`.

### Required

- `portal_id` (String) ID of the portal it belongs to. Refers to [`metorial_portal`](portal.md). **Changing it replaces the resource.**

### Optional

- `connector_id` (String) Connector the listing is for. Refers to [`metorial_connector`](connector.md). **Changing it replaces the resource.**
- `description` (String) Free-text description.
- `is_discoverable` (Boolean) Whether every consumer on the portal can find this listing in the catalog and request access. When false, only consumers who already have access through one of their groups see it. Defaults to true.
- `magic_mcp_server_id` (String) Magic MCP server the listing is for. Refers to [`metorial_magic_mcp_server`](magic_mcp_server.md). **Changing it replaces the resource.**
- `name` (String) Display name.
- `readme` (String) Longer guide shown to consumers.
- `skill_group_id` (String) Skill group the listing is for. Refers to [`metorial_skill_group`](skill_group.md). **Changing it replaces the resource.**
- `skill_id` (String) Skill the listing is for. Refers to [`metorial_skill`](skill.md). **Changing it replaces the resource.**
- `skill_marketplace_id` (String) Skill marketplace the listing is for. Refers to [`metorial_skill_marketplace`](skill_marketplace.md). **Changing it replaces the resource.**
- `skill_template_id` (String) Skill template the listing is for. **Changing it replaces the resource.**

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_portal_listing.example
  id = "<portal_id>/<id>"
}
```
