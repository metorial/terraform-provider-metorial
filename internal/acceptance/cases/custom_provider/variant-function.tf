name = "Terraform ${var.run}"
function = {
  runtime     = { identifier = "nodejs", version = "24.x" }
  source_dir  = "${var.folder}/function"
  env         = { API_KEY = var.secret }
  env_version = 1
}
