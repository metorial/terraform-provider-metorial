resource "metorial_provider_auth_credentials" "app" {
  provider_id   = var.oauth_provider
  auth_method   = "oauth"
  name          = "App ${var.run}"
  client_id     = "app"
  client_secret = var.secret
}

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

resource "metorial_provider_service_account" "first" {
  provider_setup_id = metorial_provider.first.id
  auth_config_id    = metorial_provider_auth_config.first.id
  name              = "First"
  availability      = "granted"
}

resource "metorial_provider_service_account" "second" {
  provider_setup_id = metorial_provider.first.id
  auth_config_id    = metorial_provider_auth_config.second.id
  name              = "Second"
  availability      = "granted"
}

resource "metorial_provider_service_account" "other_setup" {
  provider_setup_id = metorial_provider.second.id
  auth_config_id    = metorial_provider_auth_config.first.id
  name              = "First"
  availability      = "granted"
}
