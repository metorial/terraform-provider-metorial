resource "metorial_skill_plugin" "engineering" {
  name           = "Engineering"
  description    = "How we build software."
  skill_group_id = metorial_skill_group.engineering.id
}
