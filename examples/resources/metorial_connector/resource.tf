resource "metorial_provider" "github" {
  provider_id = "github"
  name        = "GitHub"
}

# Everybody with access gets every tool

resource "metorial_connector" "simple" {
  name         = "GitHub"
  provider_ids = [metorial_provider.github.id]
}

# Read-only tools for everybody, all tools for engineering

resource "metorial_connector" "github" {
  name         = "GitHub"
  provider_ids = [metorial_provider.github.id]

  flow = {
    middleware = [
      { redact_secrets = { direction = "both", secrets = true, pii = true, action = "mask" } }
    ]

    everyone = {
      middleware = [
        { filter_tools = { show = [{ type = "tool_annotation", annotation = "read_only" }] } }
      ]
    }

    audiences = [
      {
        key  = "engineering"
        name = "Engineering"
        middleware = [
          {
            rate_limit = { scope = "consumer", limit = 120, window_seconds = 60 }
            on_error   = { rate_limited = { message = "Slow down: {{error.message}}." } }
          }
        ]
      }
    ]
  }
}
