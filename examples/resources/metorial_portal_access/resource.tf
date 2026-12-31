resource "metorial_portal_access" "github" {
  portal_id         = metorial_portal.main.id
  consumer_group_id = metorial_consumer_group.engineering.id
  connector_id      = metorial_connector.github.id
}

resource "metorial_portal_access" "skills" {
  portal_id         = metorial_portal.main.id
  consumer_group_id = metorial_consumer_group.engineering.id
  skill_group_id    = metorial_skill_group.engineering.id
  permission        = "write"
}
