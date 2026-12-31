---
page_title: "metorial_connector_personal_connection_grant Resource"
subcategory: "Connectors"
description: |-
  Lets a consumer group connect their own accounts to the providers of a connector. It applies while `personal_connection_availability` of the connector is `granted`.
---


# metorial_connector_personal_connection_grant

Lets a consumer group connect their own accounts to the providers of a connector. It applies while `personal_connection_availability` of the connector is `granted`.

## Example Usage

```terraform
resource "metorial_connector" "github" {
  name                             = "GitHub"
  provider_ids                     = [metorial_provider.github.id]
  personal_connection_availability = "granted"
}

resource "metorial_connector_personal_connection_grant" "engineering" {
  connector_id      = metorial_connector.github.id
  consumer_group_id = metorial_consumer_group.engineering.id
}
```

## Schema

### Required

- `connector_id` (String) ID of the connector it belongs to. Refers to [`metorial_connector`](connector.md). **Changing it replaces the resource.**
- `consumer_group_id` (String) Consumer group to grant. Pass this or `consumer_profile_id`. Refers to [`metorial_consumer_group`](consumer_group.md). **Changing it replaces the resource.**

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_connector_personal_connection_grant.example
  id = "<connector_id>/<id>"
}
```
