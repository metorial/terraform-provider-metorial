resource "metorial_provider" "first" {
  provider_id = var.remote_provider
  name        = "First ${var.run}"
}

resource "metorial_provider" "second" {
  provider_id = var.other_provider
  name        = "Second ${var.run}"
}

resource "metorial_connector" "first" {
  name         = "First ${var.run}"
  provider_ids = [metorial_provider.first.id]
}

resource "metorial_connector" "second" {
  name         = "Second ${var.run}"
  provider_ids = [metorial_provider.second.id]
}

data "metorial_connector" "id" {
  id = metorial_connector.first.id
}

data "metorial_connector" "name" {
  name = metorial_connector.first.name
}
