provider_id           = var.oauth_provider
auth_method           = "oauth" # stays, there is only one
name                  = "Terraform ${var.run}"
description           = "Made by the acceptance tests"
metadata              = { team = "core" }
client_id             = "first"
client_secret         = var.secret
client_secret_version = 1
scopes                = ["read", "write"]
