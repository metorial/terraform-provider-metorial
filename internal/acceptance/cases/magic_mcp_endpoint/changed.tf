name                   = "Terraform ${var.run} renamed"
description            = "Another text"
metadata               = { team = "other" }
enable_skill_editing   = false
enable_skill_resources = false
skill_selection        = { type = "all" }
members                = [{ magic_mcp_server_id = metorial_magic_mcp_server.second.id }]
