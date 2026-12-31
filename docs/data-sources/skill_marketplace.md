---
page_title: "metorial_skill_marketplace Data Source"
subcategory: "Skills"
description: |-
  A skill marketplace is a curated collection of skill plugins.
---


# metorial_skill_marketplace

A skill marketplace is a curated collection of skill plugins.

Found by `id` or `slug` or `name`. Exactly one of them is needed, and it has to match exactly one.

## Example Usage

```terraform
data "metorial_skill_marketplace" "example" {
  slug = "acme-internal"
}
```

## Schema

### Optional

- `id` (String) Unique ID.
- `name` (String) Display name.
- `slug` (String) 

### Read-Only

- `description` (String) Free-text description. `null` clears it.
- `force_merge_or_push` (Boolean) Merge or push even when the repository changed unexpectedly.
- `merge_before_checks_pass` (Boolean) Merge pull requests before checks pass. Only applies to `pull_request` mode.
- `repository_access_mode` (String) How syncs reach linked repositories. `pull_request` opens a pull request, `default_branch` pushes directly.
- `skill_configuration_id` (String) Skill configuration for the marketplace, by ID. It can only tighten the default configuration, which always applies. `null` sets no configuration of its own.
