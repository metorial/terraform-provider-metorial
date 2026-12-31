name        = "Terraform ${var.run}"
description = "Made by the acceptance tests"
metadata    = { team = "core" }
remote      = { url = var.mcp_url, protocol = "streamable_http", oauth_config = { authorization_endpoint = "https://example.com/authorize", token_endpoint = "https://example.com/token" } }
