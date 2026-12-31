resource "metorial_portal_listing" "github" {
  portal_id       = metorial_portal.main.id
  connector_id    = metorial_connector.github.id
  is_discoverable = true # also shown to people without access, who can request it
}
