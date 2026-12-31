---
page_title: "metorial_consumer_group Resource"
subcategory: "Portals"
description: |-
  A portal consumer group is a set of consumers on a portal. Groups decide which listings each consumer sees.
---


# metorial_consumer_group

A portal consumer group is a set of consumers on a portal. Groups decide which listings each consumer sees.

## Example Usage

```terraform
resource "metorial_portal" "main" {
  name = "Acme"
}

resource "metorial_consumer_group" "engineering" {
  portal_id = metorial_portal.main.id
  name      = "Engineering"
}
```

## Schema

### Required

- `name` (String) Display name.
- `portal_id` (String) ID of the portal it belongs to. Refers to [`metorial_portal`](portal.md). **Changing it replaces the resource.**

### Optional

- `description` (String) Free-text description.
- `is_default` (Boolean) Whether this is a default group on the portal. Defaults to `false`.

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_consumer_group.example
  id = "<portal_id>/<id>"
}
```
