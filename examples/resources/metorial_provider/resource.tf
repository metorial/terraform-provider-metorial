resource "metorial_provider" "github" {
  provider_id = "github" # slug or ID
  name        = "GitHub"
  auth_method = "oauth"

  tool_filters = [
    { type = "tool_regex", pattern = "^(get|list|search)_" }
  ]

  lifecycle {
    prevent_destroy = true # replacing it disconnects everybody
  }
}
