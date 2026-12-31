name                  = "Terraform ${var.run} renamed"
description           = "Another text"
metadata              = { team = "other" }
client_id             = "second"
client_secret         = "${var.secret}-new"
client_secret_version = 2
scopes                = ["read"]
provider_id           = var.other_oauth_provider
