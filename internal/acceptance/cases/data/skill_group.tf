resource "metorial_skill_group" "first" {
  name = "First ${var.run}"
}

data "metorial_skill_group" "id" {
  id = metorial_skill_group.first.id
}

data "metorial_skill_group" "name" {
  name = metorial_skill_group.first.name
}
