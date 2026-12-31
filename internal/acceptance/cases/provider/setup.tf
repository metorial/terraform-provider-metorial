resource "metorial_provider_auth_credentials" "first" {
  provider_id   = var.oauth_provider
  auth_method   = "oauth"
  name          = "First ${var.run}"
  client_id     = "first"
  client_secret = var.secret
}

resource "metorial_provider_auth_credentials" "second" {
  provider_id   = var.oauth_provider
  auth_method   = "oauth"
  name          = "Second ${var.run}"
  client_id     = "second"
  client_secret = var.secret
}

resource "metorial_provider_config" "first" {
  provider_id = var.oauth_provider
  name        = "First ${var.run}"
  value       = {}
}

resource "metorial_provider_config" "second" {
  provider_id = var.oauth_provider
  name        = "Second ${var.run}"
  value       = {}
}
