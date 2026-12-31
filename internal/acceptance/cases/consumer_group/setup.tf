resource "metorial_portal" "first" {
  name = "Terraform ${var.run}"
}

resource "metorial_portal" "second" {
  name = "Terraform ${var.run} second"
}
