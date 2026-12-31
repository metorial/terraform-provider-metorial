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
