provider_id = var.remote_provider
name        = "Terraform ${var.run}"
description = "Made by the acceptance tests"
metadata    = { team = "core" }
value       = {} # stays, the provider takes no settings
tool_filters = [
  { type = "tool_keys", keys = ["echo", "add"] },
  { type = "tool_regex", pattern = "^get_" },
  { type = "resource_uris", uris = ["file:///a"] },
]
