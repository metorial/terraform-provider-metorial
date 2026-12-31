---
page_title: "metorial_skill_plugin_skill Resource"
subcategory: "Skills"
description: |-
  A skill plugin skill is one skill in a skill plugin.
---


# metorial_skill_plugin_skill

A skill plugin skill is one skill in a skill plugin.

## Example Usage

```terraform
data "metorial_skill" "code_review" {
  slug = "code-review-x7k2p"
}

resource "metorial_skill_plugin" "reviews" {
  name = "Reviews"
}

resource "metorial_skill_plugin_skill" "code_review" {
  skill_plugin_id = metorial_skill_plugin.reviews.id
  skill_id        = data.metorial_skill.code_review.id
}
```

## Schema

### Required

- `skill_id` (String) Skill to add to the plugin, by ID. Refers to [`metorial_skill`](skill.md). **Changing it replaces the resource.**
- `skill_plugin_id` (String) ID of the skill plugin it belongs to. Refers to [`metorial_skill_plugin`](skill_plugin.md). **Changing it replaces the resource.**

### Optional

- `client_description` (String) Client-facing description. `null` clears it.
- `client_metadata` (Any) Custom data for the client-facing skill. `null` clears it.
- `client_name` (String) Client-facing skill name. `null` clears it.
- `compatibility` (String) Compatibility notes for the skill. `null` clears it.
- `identifier` (String) Slug identifying the skill in the plugin. Defaults to the skill name. **Changing it replaces the resource.**
- `license` (String) License terms for the skill. `null` clears it.
- `skill_configuration_id` (String) Skill configuration for the plugin skill, by ID. It can only tighten the default configuration, which always applies. `null` sets no configuration of its own. Refers to [`metorial_skill_configuration`](skill_configuration.md).

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_skill_plugin_skill.example
  id = "<skill_plugin_id>/<id>"
}
```
