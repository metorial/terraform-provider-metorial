resource "metorial_skill_marketplace_plugin" "engineering" {
  skill_marketplace_id = metorial_skill_marketplace.internal.id
  skill_plugin_id      = metorial_skill_plugin.engineering.id
}
