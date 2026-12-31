variable "github_client_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "metorial_provider_auth_credentials" "github" {
  provider_id           = "github" # slug or ID
  auth_method           = "oauth"
  name                  = "Acme GitHub App"
  client_id             = "Iv1.0123456789abcdef"
  client_secret         = var.github_client_secret # never in state
  client_secret_version = 1                        # raise it to send a new secret
  scopes                = ["repo", "read:org"]
}
