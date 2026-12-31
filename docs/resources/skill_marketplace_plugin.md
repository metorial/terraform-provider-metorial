---
page_title: "metorial_skill_marketplace_plugin Resource"
subcategory: "Skills"
description: |-
  A skill marketplace plugin is one plugin in a skill marketplace.
---


# metorial_skill_marketplace_plugin

A skill marketplace plugin is one plugin in a skill marketplace.

## Example Usage

```terraform
resource "metorial_skill_marketplace_plugin" "engineering" {
  skill_marketplace_id = metorial_skill_marketplace.internal.id
  skill_plugin_id      = metorial_skill_plugin.engineering.id
}
```

## Schema

### Required

- `skill_marketplace_id` (String) ID of the skill marketplace it belongs to. Refers to [`metorial_skill_marketplace`](skill_marketplace.md). **Changing it replaces the resource.**
- `skill_plugin_id` (String) Skill plugin to add to the marketplace, by ID. Refers to [`metorial_skill_plugin`](skill_plugin.md). **Changing it replaces the resource.**

### Optional

- `identifier` (String) Slug identifying the plugin in the marketplace. Defaults to the plugin name. **Changing it replaces the resource.**
- `skill_configuration_id` (String) Skill configuration for the plugin link, by ID. It can only tighten the default configuration, which always applies. `null` sets no configuration of its own. Refers to [`metorial_skill_configuration`](skill_configuration.md). **Changing it replaces the resource.**

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_skill_marketplace_plugin.example
  id = "<skill_marketplace_id>/<id>"
}
```
