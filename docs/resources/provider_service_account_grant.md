---
page_title: "metorial_provider_service_account_grant Resource"
subcategory: "Providers"
description: |-
  Lets a consumer group use a service account with availability `granted`.
---


# metorial_provider_service_account_grant

Lets a consumer group use a service account with availability `granted`.

## Example Usage

```terraform
resource "metorial_provider_service_account_grant" "engineering" {
  provider_setup_id  = metorial_provider.linear.id
  service_account_id = metorial_provider_service_account.linear.id
  consumer_group_id  = metorial_consumer_group.engineering.id
}
```

## Schema

### Required

- `consumer_group_id` (String) Consumer group to grant. Pass this or `consumer_profile_id`. Refers to [`metorial_consumer_group`](consumer_group.md). **Changing it replaces the resource.**
- `provider_setup_id` (String) ID of the provider it belongs to. Refers to [`metorial_provider`](provider.md). **Changing it replaces the resource.**
- `service_account_id` (String) ID of the provider service account it belongs to. Refers to [`metorial_provider_service_account`](provider_service_account.md). **Changing it replaces the resource.**

### Optional

- `is_default` (Boolean) When `true`, the service account is preselected for the group’s members. Defaults to `false` on create.

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_provider_service_account_grant.example
  id = "<provider_setup_id>/<service_account_id>/<id>"
}
```
