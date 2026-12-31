---
page_title: "metorial_consumer_group Data Source"
subcategory: "Portals"
description: |-
  A portal consumer group is a set of consumers on a portal. Groups decide which listings each consumer sees.
---


# metorial_consumer_group

A portal consumer group is a set of consumers on a portal. Groups decide which listings each consumer sees.

Found by `id` or `name`. Exactly one of them is needed, and it has to match exactly one.

## Example Usage

```terraform
data "metorial_portal" "main" {
  slug = "acme"
}

data "metorial_consumer_group" "everyone" {
  portal_id = data.metorial_portal.main.id
  name      = "Everyone"
}
```

## Schema

### Required

- `portal_id` (String) ID of the portal it belongs to. The API doesn't return it, so changes from outside aren't noticed.

### Optional

- `id` (String) Unique ID.
- `name` (String) Display name.

### Read-Only

- `description` (String) Free-text description.
- `is_default` (Boolean) Whether this is a default group on the portal.
