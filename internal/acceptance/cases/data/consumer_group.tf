resource "metorial_portal" "first" {
  name = "Terraform ${var.run}"
}

resource "metorial_consumer_group" "first" {
  portal_id = metorial_portal.first.id
  name      = "First"
}

resource "metorial_consumer_group" "second" {
  portal_id = metorial_portal.first.id
  name      = "Second"
}

data "metorial_consumer_group" "id" {
  portal_id = metorial_portal.first.id
  id        = metorial_consumer_group.first.id
}

data "metorial_consumer_group" "name" {
  portal_id = metorial_portal.first.id
  name      = metorial_consumer_group.first.name
}
