---
page_title: "metorial_skill_plugin Resource"
subcategory: "Skills"
description: |-
  A skill plugin is a set of skills distributed through a skill marketplace.
---


# metorial_skill_plugin

A skill plugin is a set of skills distributed through a skill marketplace.

## Example Usage

```terraform
resource "metorial_skill_plugin" "engineering" {
  name           = "Engineering"
  description    = "How we build software."
  skill_group_id = metorial_skill_group.engineering.id
}
```

## Schema

### Optional

- `category` (String) Category for grouping plugins on the marketplace. `null` clears it.
- `description` (String) Free-text description. `null` clears it.
- `long_description` (String) Longer description shown on the marketplace. `null` clears it.
- `name` (String) The plugin name. Required unless skill_group_id is set, in which case it defaults to the group name.
- `skill_configuration_id` (String) Skill configuration for the plugin, by ID. It can only tighten the default configuration, which always applies. `null` sets no configuration of its own. Refers to [`metorial_skill_configuration`](skill_configuration.md).
- `skill_group_id` (String) Creates the plugin from a skill group. The group's skills are synced into the plugin automatically and cannot be edited on the plugin directly. Name and description are copied from the group once and can be changed afterwards. Refers to [`metorial_skill_group`](skill_group.md).

### Read-Only

- `id` (String) Unique ID.
- `slug` (String) 

## Import

```terraform
import {
  to = metorial_skill_plugin.example
  id = "<id>"
}
```
