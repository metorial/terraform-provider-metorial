---
page_title: "metorial_connector_audience_grant Resource"
subcategory: "Connectors"
description: |-
  An audience grant puts a consumer group into an audience of a connector’s flow. Members get the providers and tools behind that audience’s Audience blocks.
---


# metorial_connector_audience_grant

An audience grant puts a consumer group into an audience of a connector’s flow. Members get the providers and tools behind that audience’s Audience blocks.

The group also gets access to the connector, as long as it is in one of its audiences. Deleting a `metorial_portal_access` of the group to the connector takes it out of the audiences too.

## Example Usage

```terraform
resource "metorial_connector_audience_grant" "engineering" {
  connector_id      = metorial_connector.github.id
  audience_id       = metorial_connector.github.audience_ids["engineering"]
  consumer_group_id = metorial_consumer_group.engineering.id
}

# The grant only puts the group into the audience. Access to the connector comes from here.

resource "metorial_portal_access" "github" {
  portal_id         = metorial_portal.main.id
  consumer_group_id = metorial_consumer_group.engineering.id
  connector_id      = metorial_connector.github.id
}
```

## Schema

### Required

- `audience_id` (String) Node ID of the Audience block in the connector’s flow. **Changing it replaces the resource.**
- `connector_id` (String) ID of the connector it belongs to. Refers to [`metorial_connector`](connector.md). **Changing it replaces the resource.**
- `consumer_group_id` (String) Consumer group to grant. Refers to [`metorial_consumer_group`](consumer_group.md). **Changing it replaces the resource.**

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_connector_audience_grant.example
  id = "<connector_id>/<id>"
}
```
