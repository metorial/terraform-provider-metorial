terraform {
  required_version = ">= 1.11"
  required_providers {
    metorial = { source = "metorial/metorial", version = "~> 1.0" }
  }
}

provider "metorial" {} # METORIAL_API_KEY

variable "github_client_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

# How Metorial reaches GitHub

resource "metorial_provider_auth_credentials" "github" {
  provider_id           = "github" # slug or ID
  auth_method           = "oauth"
  name                  = "Acme GitHub App"
  client_id             = "Iv1.0123456789abcdef"
  client_secret         = var.github_client_secret # never in state
  client_secret_version = 1                        # raise it to send a new secret
  scopes                = ["repo", "read:org"]
}

resource "metorial_provider" "github" {
  provider_id         = "github"
  name                = "GitHub"
  auth_method         = "oauth"
  auth_credentials_id = metorial_provider_auth_credentials.github.id

  tool_filters = [
    { type = "tool_regex", pattern = "^(get|list|search)_" }
  ]
}

# What people are offered

resource "metorial_connector" "github" {
  name         = "GitHub"
  description  = "Read issues, pull requests and code."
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

data "metorial_skill" "code_review" {
  slug = "code-review-x7k2p"
}

resource "metorial_skill_group" "engineering" {
  name      = "Engineering"
  skill_ids = [data.metorial_skill.code_review.id]
}

resource "metorial_skill_plugin" "engineering" {
  name           = "Engineering"
  skill_group_id = metorial_skill_group.engineering.id
}

resource "metorial_skill_marketplace" "internal" {
  name = "Acme Internal"
}

resource "metorial_skill_marketplace_plugin" "engineering" {
  skill_marketplace_id = metorial_skill_marketplace.internal.id
  skill_plugin_id      = metorial_skill_plugin.engineering.id
}

# Who gets it

resource "metorial_portal" "main" {
  name = "Acme"
}

resource "metorial_consumer_group" "engineering" {
  portal_id = metorial_portal.main.id
  name      = "Engineering"
}

resource "metorial_portal_access" "github" {
  portal_id         = metorial_portal.main.id
  consumer_group_id = metorial_consumer_group.engineering.id
  connector_id      = metorial_connector.github.id
}

resource "metorial_portal_access" "skills" {
  portal_id         = metorial_portal.main.id
  consumer_group_id = metorial_consumer_group.engineering.id
  skill_group_id    = metorial_skill_group.engineering.id
  permission        = "write"
}

resource "metorial_portal_access" "marketplace" {
  portal_id            = metorial_portal.main.id
  consumer_group_id    = metorial_consumer_group.engineering.id
  skill_marketplace_id = metorial_skill_marketplace.internal.id
  permission           = "read"
}

resource "metorial_connector_audience_grant" "engineering" {
  connector_id      = metorial_connector.github.id
  audience_id       = metorial_connector.github.audience_ids["engineering"]
  consumer_group_id = metorial_consumer_group.engineering.id
}
