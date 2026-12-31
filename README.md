# Terraform Provider for Metorial

Manage [Metorial](https://metorial.com) with Terraform or OpenTofu, version 1.11 or newer.

```terraform
terraform {
  required_version = ">= 1.11"
  required_providers {
    metorial = {
      source  = "metorial/metorial"
      version = "~> 1.0"
    }
  }
}

provider "metorial" {} # reads METORIAL_API_KEY

resource "metorial_portal" "main" {
  name = "Acme"
}

resource "metorial_consumer_group" "engineering" {
  portal_id = metorial_portal.main.id
  name      = "Engineering"
}
```

The resources and data sources are described in [`docs/`](docs/index.md), with an example for each in
[`examples/`](examples).

## Settings

| Setting | Environment variable | |
| --- | --- | --- |
| `api_key` | `METORIAL_API_KEY` | Secret API key. Better set through the environment than in the config. |
| `api_host` | `METORIAL_API_HOST` | Address of the API, only for on-premises installations. |
| `instance_id` | `METORIAL_INSTANCE_ID` | Only for keys that reach several instances and service accounts. |

## License

[Apache License 2.0](LICENSE)
