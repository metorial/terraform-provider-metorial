resource "metorial_magic_mcp_group" "internal" {
  name                 = "Internal"
  magic_mcp_server_ids = [metorial_magic_mcp_server.github.id]
}
