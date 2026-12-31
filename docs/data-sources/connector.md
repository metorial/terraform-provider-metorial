---
page_title: "metorial_connector Data Source"
subcategory: "Connectors"
description: |-
  A connector is what you offer people: one or more provider setups, who can use them, and the flow that shapes their tools. Accounts belong to the setups, so people connect once for every connector that has the same setup.
---


# metorial_connector

A connector is what you offer people: one or more provider setups, who can use them, and the flow that shapes their tools. Accounts belong to the setups, so people connect once for every connector that has the same setup.

Found by `id` or `name`. Exactly one of them is needed, and it has to match exactly one.

## Example Usage

```terraform
data "metorial_connector" "example" {
  name = "GitHub"
}
```

## Schema

### Optional

- `id` (String) Unique ID.
- `name` (String) Display name, at most 255 characters. Can’t be blank.

### Read-Only

- `description` (String) Free-text description.
- `metadata` (Map of String) Custom data to identify or organize the connector.
- `personal_connection_availability` (String) Who can connect their own accounts. `granted` limits it to the consumer groups with a `metorial_connector_personal_connection_grant`. `disabled` needs a default service account that is available to everyone for each provider.
- `provider_ids` (List of String) IDs of the `metorial_provider` setups it offers. The order counts: the first one is the main one.
