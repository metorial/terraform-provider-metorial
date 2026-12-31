resource "metorial_connector_audience_grant" "engineering" {
  connector_id      = metorial_connector.github.id
  audience_id       = metorial_connector.github.audience_ids["engineering"]
  consumer_group_id = metorial_consumer_group.engineering.id
}

# The grant only puts the group into the audience. Access to the connector comes from here.

resource "metorial_portal_access" "github" {
  portal_id         = metorial_portal.main.id
  consumer_group_id = metorial_consumer_group.engineering.id
  connector_id      = metorial_connector.github.id
}
