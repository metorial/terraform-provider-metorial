---
page_title: "Metorial Provider"
description: |-
  Manage providers, connectors, Magic MCP, skills and portals of Metorial.
---

# Metorial Provider

Manage providers, connectors, Magic MCP, skills and portals of Metorial. It works with Terraform and OpenTofu,
version 1.11 or newer.

## Example Usage

```terraform
terraform {
  required_version = ">= 1.11"
  required_providers {
    metorial = { source = "metorial/metorial", version = "~> 1.0" }
  }
}

provider "metorial" {} # METORIAL_API_KEY

resource "metorial_portal" "main" {
  name = "Acme"
}

resource "metorial_consumer_group" "engineering" {
  portal_id = metorial_portal.main.id
  name      = "Engineering"
}
```

## Authentication

The provider needs an API key of the instance it manages, in `METORIAL_API_KEY`.

## Schema

### Optional

- `api_key` (String, Sensitive) API key. Defaults to `METORIAL_API_KEY`.
- `api_host` (String) Address of the API, for on-prem. Defaults to `METORIAL_API_HOST`.
- `instance_id` (String) Only for keys that reach several instances. Defaults to `METORIAL_INSTANCE_ID`.
