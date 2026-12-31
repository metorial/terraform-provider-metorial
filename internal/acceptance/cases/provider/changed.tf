name                = "Terraform ${var.run} renamed"
description         = "Another text"
metadata            = { team = "other", tier = "1" }
version_id          = var.oauth_provider_other_version
auth_credentials_id = metorial_provider_auth_credentials.second.id
config_id           = metorial_provider_config.second.id
tool_filters        = [{ type = "tool_regex", pattern = "^(get|list)_" }]
