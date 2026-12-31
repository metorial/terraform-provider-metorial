resource "metorial_skill_configuration" "first" {
  allow_scripts = true
}

resource "metorial_skill_configuration" "second" {
  allow_scripts = false
}

resource "metorial_skill_marketplace" "first" {
  name = "First ${var.run}"
}

resource "metorial_skill_plugin" "first" {
  name = "First ${var.run}"
}

resource "metorial_skill_plugin" "second" {
  name = "Second ${var.run}"
}

resource "metorial_skill_marketplace" "second" {
  name = "Second ${var.run}"
}
