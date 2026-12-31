variable "linear_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "metorial_provider_auth_config" "linear" {
  provider_id   = "linear"
  auth_method   = "api_key"
  name          = "Acme Linear"
  value         = { token = var.linear_token } # never in state
  value_version = 1                            # raise it to send a new token
}
