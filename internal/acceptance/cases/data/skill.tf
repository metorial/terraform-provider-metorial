data "metorial_skill" "id" {
  id = var.skill
}

data "metorial_skill" "slug" {
  slug = data.metorial_skill.id.slug
}
