name                   = "Terraform ${var.run}"
description            = "Made by the acceptance tests"
metadata               = { team = "core" }
enable_skill_editing   = true
enable_skill_resources = true
skill_selection = {
  type            = "selected"
  skill_ids       = [var.skill]
  skill_group_ids = [metorial_skill_group.first.id]
}
members = [
  { magic_mcp_server_id = metorial_magic_mcp_server.first.id },
  {
    magic_mcp_server_id = metorial_magic_mcp_server.second.id
    tool_filters = [
      { type = "tool_keys", keys = ["echo"] },
      { type = "tool_regex", pattern = "^get_" },
      { type = "resource_uris", uris = ["file:///a"] },
    ]
  },
]
