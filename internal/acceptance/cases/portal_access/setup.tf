resource "metorial_portal" "first" {
  name = "Terraform ${var.run}"
}

resource "metorial_consumer_group" "first" {
  portal_id = metorial_portal.first.id
  name      = "First"
}

resource "metorial_consumer_group" "second" {
  portal_id = metorial_portal.first.id
  name      = "Second"
}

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

resource "metorial_skill_group" "first" {
  name = "First ${var.run}"
}

resource "metorial_skill_marketplace" "first" {
  name = "First ${var.run}"
}

resource "metorial_skill_plugin" "first" {
  name = "First ${var.run}"
}

resource "metorial_skill_marketplace_plugin" "first" {
  skill_marketplace_id = metorial_skill_marketplace.first.id
  skill_plugin_id      = metorial_skill_plugin.first.id
}

resource "metorial_portal" "second" {
  name = "Terraform second ${var.run}"
}

resource "metorial_consumer_group" "other_portal" {
  portal_id = metorial_portal.second.id
  name      = "First"
}
