---
page_title: "metorial_skill Data Source"
subcategory: "Skills"
description: |-
  A skill is a reusable composition of provider and integration capabilities.
---


# metorial_skill

A skill is a reusable composition of provider and integration capabilities.

Found by `id` or `slug`. Exactly one of them is needed, and it has to match exactly one.

## Example Usage

```terraform
data "metorial_skill" "example" {
  slug = "code-review-x7k2p"
}
```

## Schema

### Optional

- `id` (String) Unique ID.
- `slug` (String) URL-safe name, unique within the instance.

### Read-Only

- `client_description` (String) Client-facing description.
- `client_metadata` (Any) Custom data for the client-facing skill.
- `client_name` (String) Client-facing skill name. Defaults to `name`. Lowercase letters, numbers, and hyphens.
- `compatibility` (String) Compatibility notes for the skill.
- `description` (String) Free-text description.
- `license` (String) License terms for the skill.
- `metadata` (Map of String) Custom data to identify or organize the skill.
- `name` (String) Display name.
