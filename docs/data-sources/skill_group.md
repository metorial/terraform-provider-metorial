---
page_title: "metorial_skill_group Data Source"
subcategory: "Skills"
description: |-
  A skill group is a reusable collection of skills.
---


# metorial_skill_group

A skill group is a reusable collection of skills.

Found by `id` or `name`. Exactly one of them is needed, and it has to match exactly one.

## Example Usage

```terraform
data "metorial_skill_group" "example" {
  name = "Engineering"
}
```

## Schema

### Optional

- `id` (String) Unique ID.
- `name` (String) Display name.

### Read-Only

- `allow_consumer_skill_assignment` (Boolean) Allow consumers to assign their skills to the group.
- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data to identify or organize the skill group.
- `skill_ids` (Set of String) Skills to add to the group, by ID.
