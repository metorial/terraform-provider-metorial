name               = "Terraform ${var.run}"
description        = "Made by the acceptance tests"
metadata           = { team = "core" }
client_description = "What an agent reads"
client_metadata    = { level = 1, tags = ["a"] }
source_dir         = "${var.folder}/folder"
client_name        = "terraform-skill"
license            = "MIT"
compatibility      = "Needs a shell"
