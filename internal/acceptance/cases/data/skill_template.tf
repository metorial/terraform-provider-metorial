data "metorial_skill_template" "id" {
  id = var.skill_template
}

data "metorial_skill_template" "name" {
  name = data.metorial_skill_template.id.name
}
