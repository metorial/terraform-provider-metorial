resource "metorial_skill_configuration" "first" {
  allow_scripts = true
}

resource "metorial_skill_configuration" "second" {
  allow_scripts = false
}

resource "metorial_skill_group" "first" {
  name = "First ${var.run}"
}

resource "metorial_skill_group" "second" {
  name = "Second ${var.run}"
}
