name                = "Terraform ${var.run} renamed"
description         = "Another text"
metadata            = { team = "other" }
value               = { accessToken = "${var.secret}-new" }
value_version       = 2
tool_filters        = [{ type = "tool_regex", pattern = "^(get|list)_" }]
auth_credentials_id = metorial_provider_auth_credentials.second.id
