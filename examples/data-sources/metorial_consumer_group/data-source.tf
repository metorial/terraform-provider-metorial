data "metorial_portal" "main" {
  slug = "acme"
}

data "metorial_consumer_group" "everyone" {
  portal_id = data.metorial_portal.main.id
  name      = "Everyone"
}
