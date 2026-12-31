resource "metorial_skill_configuration" "strict" {
  allow_scripts           = false
  allowed_file_extensions = [".md", ".txt"]
  security_review_policy  = "block"
}
