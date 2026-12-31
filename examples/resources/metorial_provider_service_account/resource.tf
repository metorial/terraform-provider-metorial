variable "linear_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "metorial_provider" "linear" {
  provider_id = "linear"
  name        = "Linear"
  auth_method = "api_key"
}

resource "metorial_provider_auth_config" "linear" {
  provider_id   = "linear"
  auth_method   = "api_key"
  value         = { token = var.linear_token }
  value_version = 1
}

resource "metorial_provider_service_account" "linear" {
  provider_setup_id = metorial_provider.linear.id
  auth_config_id    = metorial_provider_auth_config.linear.id
  name              = "Acme Linear"
  availability      = "granted"
}
