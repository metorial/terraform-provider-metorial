name        = "Terraform ${var.run} renamed"
description = "Another text"
metadata    = { team = "other" }
remote      = { url = "${var.mcp_url}?changed", protocol = "stateless", oauth_config = { authorization_endpoint = "https://example.com/other", token_endpoint = "https://example.com/token" } }
