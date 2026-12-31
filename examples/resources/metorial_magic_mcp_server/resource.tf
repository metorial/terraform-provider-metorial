resource "metorial_magic_mcp_server" "github" {
  name         = "GitHub"
  connector_id = metorial_connector.github.id
}
