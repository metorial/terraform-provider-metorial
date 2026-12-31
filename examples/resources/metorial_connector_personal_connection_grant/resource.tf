resource "metorial_connector" "github" {
  name                             = "GitHub"
  provider_ids                     = [metorial_provider.github.id]
  personal_connection_availability = "granted"
}

resource "metorial_connector_personal_connection_grant" "engineering" {
  connector_id      = metorial_connector.github.id
  consumer_group_id = metorial_consumer_group.engineering.id
}
