---
page_title: "metorial_skill_group Resource"
subcategory: "Skills"
description: |-
  A skill group is a reusable collection of skills.
---


# metorial_skill_group

A skill group is a reusable collection of skills.

## Example Usage

```terraform
data "metorial_skill" "code_review" {
  slug = "code-review-x7k2p"
}

resource "metorial_skill_group" "engineering" {
  name      = "Engineering"
  skill_ids = [data.metorial_skill.code_review.id]
}
```

## Schema

### Required

- `name` (String) Display name.

### Optional

- `allow_consumer_skill_assignment` (Boolean) Allow consumers to assign their skills to the group.
- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data to identify or organize the skill group.
- `skill_ids` (Set of String) Skills to add to the group, by ID. Refers to [`metorial_skill`](skill.md). Defaults to `[]`.

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_skill_group.example
  id = "<id>"
}
```
