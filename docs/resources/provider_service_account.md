---
page_title: "metorial_provider_service_account Resource"
subcategory: "Providers"
description: |-
  An account that people share instead of connecting their own.
---


# metorial_provider_service_account

An account that people share instead of connecting their own.

## Example Usage

```terraform
variable "linear_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "metorial_provider" "linear" {
  provider_id = "linear"
  name        = "Linear"
  auth_method = "api_key"
}

resource "metorial_provider_auth_config" "linear" {
  provider_id   = "linear"
  auth_method   = "api_key"
  value         = { token = var.linear_token }
  value_version = 1
}

resource "metorial_provider_service_account" "linear" {
  provider_setup_id = metorial_provider.linear.id
  auth_config_id    = metorial_provider_auth_config.linear.id
  name              = "Acme Linear"
  availability      = "granted"
}
```

## Schema

### Required

- `auth_config_id` (String) The account, for the provider of the setup. Refers to [`metorial_provider_auth_config`](provider_auth_config.md). **Changing it replaces the resource.**
- `availability` (String) `everyone` lets everybody with access use it. `granted` limits it to groups with a `metorial_provider_service_account_grant`. One of `everyone`, `granted`.
- `name` (String) Display name. Consumers see it as the account’s label.
- `provider_setup_id` (String) ID of the provider it belongs to. Refers to [`metorial_provider`](provider.md). **Changing it replaces the resource.**

### Optional

- `description` (String) Free-text description.
- `is_default` (Boolean) When `true`, consumers use this account unless they connect their own or pick another. Requires `availability` `everyone`. The previous default service account stops being the default.

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_provider_service_account.example
  id = "<provider_setup_id>/<id>"
}
```
