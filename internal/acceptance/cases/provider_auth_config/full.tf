provider_id         = var.oauth_provider # stays, the others belong to it
auth_method         = "oauth"            # stays, there is only one
name                = "Terraform ${var.run}"
description         = "Made by the acceptance tests"
metadata            = { team = "core" }
auth_credentials_id = metorial_provider_auth_credentials.first.id
value               = { accessToken = var.secret }
value_version       = 1
tool_filters = [
  { type = "tool_keys", keys = ["echo", "add"] },
  { type = "tool_regex", pattern = "^get_" },
  { type = "resource_uris", uris = ["file:///a"] },
]
