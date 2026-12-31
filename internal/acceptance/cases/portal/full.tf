name        = "Terraform ${var.run}"
description = "Made by the acceptance tests"

allowed_redirect_url_filters = [
  { url = "https://one.example.com/*" },
  { url = "https://two.example.com/*" },
]

session_expiry_time_in_seconds  = 7200
allow_consumer_skill_authoring  = true
allow_consumer_skill_publishing = true
allow_consumer_ai_requests      = true
tool_mode                       = "tools"
allow_client_tool_mode          = false

skill_configuration = {
  allow_scripts                  = true
  allowed_file_extensions        = [".md", ".txt"]
  allow_non_standard_directories = true
}
