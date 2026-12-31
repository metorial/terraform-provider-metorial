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

resource "metorial_connector" "first" {
  name         = "First ${var.run}"
  provider_ids = [metorial_provider.first.id]
  flow = {
    audiences = [{ key = "one", name = "One" }, { key = "two", name = "Two" }]
  }
}

resource "metorial_connector" "second" {
  name         = "Second ${var.run}"
  provider_ids = [metorial_provider.first.id]
  flow = {
    audiences = [{ key = "one", name = "One" }]
  }
}
