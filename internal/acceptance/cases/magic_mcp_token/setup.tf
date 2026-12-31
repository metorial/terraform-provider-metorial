resource "metorial_provider" "first" {
  provider_id = var.remote_provider
  name        = "First ${var.run}"
}

resource "metorial_provider" "second" {
  provider_id = var.other_provider
  name        = "Second ${var.run}"
}

resource "metorial_connector" "first" {
  name         = "First ${var.run}"
  provider_ids = [metorial_provider.first.id]
}

resource "metorial_connector" "second" {
  name         = "Second ${var.run}"
  provider_ids = [metorial_provider.second.id]
}

resource "metorial_magic_mcp_server" "first" {
  name         = "First ${var.run}"
  connector_id = metorial_connector.first.id
}

resource "metorial_magic_mcp_server" "second" {
  name         = "Second ${var.run}"
  connector_id = metorial_connector.second.id
}

resource "metorial_magic_mcp_endpoint" "first" {
  name    = "First ${var.run}"
  members = [{ magic_mcp_server_id = metorial_magic_mcp_server.first.id }]
}

resource "metorial_magic_mcp_group" "first" {
  name = "First ${var.run}"
}

resource "metorial_magic_mcp_group" "second" {
  name = "Second ${var.run}"
}
