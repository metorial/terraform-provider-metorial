name         = "Terraform ${var.run} renamed"
description  = "Another text"
metadata     = { team = "other" }
tool_filters = [{ type = "tool_regex", pattern = "^(get|list)_" }]
provider_id  = var.other_provider
