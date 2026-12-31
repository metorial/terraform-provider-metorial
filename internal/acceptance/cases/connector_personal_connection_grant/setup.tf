resource "metorial_portal" "first" {
  name = "Terraform ${var.run}"
}

resource "metorial_consumer_group" "first" {
  portal_id = metorial_portal.first.id
  name      = "First"
}

resource "metorial_consumer_group" "second" {
  portal_id = metorial_portal.first.id
  name      = "Second"
}

resource "metorial_provider" "first" {
  provider_id = var.remote_provider
  name        = "First ${var.run}"
}

resource "metorial_provider" "second" {
  provider_id = var.other_provider
  name        = "Second ${var.run}"
}

resource "metorial_connector" "first" {
  name                             = "First ${var.run}"
  personal_connection_availability = "granted"
  provider_ids                     = [metorial_provider.first.id]
}

resource "metorial_connector" "second" {
  name                             = "Second ${var.run}"
  personal_connection_availability = "granted"
  provider_ids                     = [metorial_provider.second.id]
}
