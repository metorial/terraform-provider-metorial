name                             = "Terraform ${var.run}"
description                      = "Made by the acceptance tests"
metadata                         = { team = "core" }
provider_ids                     = [metorial_provider.first.id]
personal_connection_availability = "granted"

flow = {
  middleware = [
    { redact_secrets = { direction = "both", secrets = true, pii = true, action = "mask" } },
  ]
  everyone = {
    middleware = [
      { filter_tools = { show = [{ type = "tool_annotation", annotation = "read_only" }] } },
    ]
  }
  audiences = [
    {
      key  = "engineering"
      name = "Engineering"
      middleware = [
        {
          rate_limit = { scope = "consumer", limit = 120, window_seconds = 60 }
          on_error   = { rate_limited = { message = "Slow down." } }
        },
      ]
    },
  ]
}
