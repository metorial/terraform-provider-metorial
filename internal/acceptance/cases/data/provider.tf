resource "metorial_provider" "first" {
  provider_id = var.remote_provider
  name        = "First ${var.run}"
}

data "metorial_provider" "id" {
  id = metorial_provider.first.id
}

data "metorial_provider" "name" {
  name = metorial_provider.first.name
}
