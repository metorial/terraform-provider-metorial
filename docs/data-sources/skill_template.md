---
page_title: "metorial_skill_template Data Source"
subcategory: "Skills"
description: |-
  A skill template is a reusable starting point for creating skills.
---


# metorial_skill_template

A skill template is a reusable starting point for creating skills.

Found by `id` or `name`. Exactly one of them is needed, and it has to match exactly one.

## Example Usage

```terraform
data "metorial_skill_template" "example" {
  name = "Incident Report"
}
```

## Schema

### Optional

- `id` (String) Unique ID.
- `name` (String) 

### Read-Only

- `description` (String) 
- `owner` (String) 
- `slug` (String) 
- `store_id` (String) 
