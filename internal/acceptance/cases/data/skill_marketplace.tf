resource "metorial_skill_marketplace" "first" {
  name = "First ${var.run}"
}

data "metorial_skill_marketplace" "id" {
  id = metorial_skill_marketplace.first.id
}

data "metorial_skill_marketplace" "slug" {
  slug = metorial_skill_marketplace.first.slug
}

data "metorial_skill_marketplace" "name" {
  name = metorial_skill_marketplace.first.name
}
