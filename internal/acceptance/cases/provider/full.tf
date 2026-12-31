name                = "Terraform ${var.run}"
description         = "Made by the acceptance tests"
metadata            = { team = "core" }
provider_id         = var.oauth_provider # stays, the others belong to it
version_id          = var.oauth_provider_version
auth_method         = "oauth" # stays, there is only one
auth_credentials_id = metorial_provider_auth_credentials.first.id
config_id           = metorial_provider_config.first.id
tool_filters = [
  { type = "tool_keys", keys = ["echo", "add"] },
  { type = "tool_regex", pattern = "^get_" },
  { type = "resource_uris", uris = ["file:///a"] },
]
