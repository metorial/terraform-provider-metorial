resource "metorial_provider_auth_credentials" "app" {
  provider_id   = var.oauth_provider
  auth_method   = "oauth"
  name          = "App ${var.run}"
  client_id     = "app"
  client_secret = var.secret
}

resource "metorial_provider" "first" {
  provider_id         = var.oauth_provider
  auth_method         = "oauth"
  auth_credentials_id = metorial_provider_auth_credentials.app.id
  name                = "First ${var.run}"
}

resource "metorial_provider" "second" {
  provider_id         = var.oauth_provider
  auth_method         = "oauth"
  auth_credentials_id = metorial_provider_auth_credentials.app.id
  name                = "Second ${var.run}"
}

resource "metorial_connector" "first" {
  name         = "First ${var.run}"
  provider_ids = [metorial_provider.first.id]
}

resource "metorial_connector" "second" {
  name         = "Second ${var.run}"
  provider_ids = [metorial_provider.second.id]
}

resource "metorial_provider_auth_config" "first" {
  provider_id = var.oauth_provider
  auth_method = "oauth"
  name        = "First ${var.run}"
  value       = { accessToken = var.secret }
}

resource "metorial_provider_auth_config" "second" {
  provider_id = var.oauth_provider
  auth_method = "oauth"
  name        = "Second ${var.run}"
  value       = { accessToken = var.secret }
}
