resource "metorial_magic_mcp_token" "ci" {
  name                = "CI"
  magic_mcp_server_id = metorial_magic_mcp_server.github.id
}

output "ci_token" {
  value     = metorial_magic_mcp_token.ci.secret
  sensitive = true
}
