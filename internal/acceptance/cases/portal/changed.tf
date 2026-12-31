name        = "Terraform ${var.run} renamed"
description = "Another text"

allowed_redirect_url_filters = [{ url = "https://three.example.com/*" }]

session_expiry_time_in_seconds  = 86400
allow_consumer_skill_authoring  = false
allow_consumer_skill_publishing = false
allow_consumer_ai_requests      = false
tool_mode                       = "code"
allow_client_tool_mode          = true

skill_configuration = {
  allow_scripts                  = false
  allowed_file_extensions        = [".md"]
  allow_non_standard_directories = false
}
