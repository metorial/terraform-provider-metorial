---
page_title: "metorial_skill_marketplace Resource"
subcategory: "Skills"
description: |-
  A skill marketplace is a curated collection of skill plugins.
---


# metorial_skill_marketplace

A skill marketplace is a curated collection of skill plugins.

## Example Usage

```terraform
resource "metorial_skill_marketplace" "internal" {
  name        = "Acme Internal"
  description = "Skills for everybody at Acme."
}
```

## Schema

### Required

- `name` (String) Display name.

### Optional

- `description` (String) Free-text description. `null` clears it.
- `force_merge_or_push` (Boolean) Merge or push even when the repository changed unexpectedly.
- `merge_before_checks_pass` (Boolean) Merge pull requests before checks pass. Only applies to `pull_request` mode.
- `repository_access_mode` (String) How syncs reach linked repositories. `pull_request` opens a pull request, `default_branch` pushes directly. One of `pull_request`, `default_branch`.
- `skill_configuration_id` (String) Skill configuration for the marketplace, by ID. It can only tighten the default configuration, which always applies. `null` sets no configuration of its own. Refers to [`metorial_skill_configuration`](skill_configuration.md).

### Read-Only

- `id` (String) Unique ID.
- `slug` (String) 

## Import

```terraform
import {
  to = metorial_skill_marketplace.example
  id = "<id>"
}
```
