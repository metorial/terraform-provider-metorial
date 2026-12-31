resource "metorial_portal" "first" {
  name = "Terraform ${var.run}"
}

data "metorial_portal" "id" {
  id = metorial_portal.first.id
}

data "metorial_portal" "slug" {
  slug = metorial_portal.first.slug
}
