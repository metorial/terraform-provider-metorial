resource "metorial_provider" "first" {
  provider_id = var.remote_provider
  name        = "First ${var.run}"
}

resource "metorial_provider" "second" {
  provider_id = var.other_provider
  name        = "Second ${var.run}"
}
