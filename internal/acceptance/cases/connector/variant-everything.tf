name         = "Terraform ${var.run}"
provider_ids = [metorial_provider.first.id, metorial_provider.second.id]

flow = {
  discard_draft   = true
  adopt_audiences = ["engineering"]

  agent = {
    instructions = "Be kind."
    error_format = "protocol"
  }

  middleware = [
    {
      key   = "check"
      label = "Check"
      when  = "args.title != 'x'"
      access_check = {
        source     = <<-EOT
          import { allow, checkAccess } from 'metorial/access'

          checkAccess(() => allow())
        EOT
        timeout_ms = 1000
      }
    },
    {
      rate_limit = { scope = "consumer", limit = 120, window_seconds = 60, when_exceeded = "wait", count = "writes" }
      on_error   = { rate_limited = { message = "Slow down.", format = "protocol" } }
    },
    {
      redact_secrets = {
        direction           = "both"
        secrets             = true
        pii                 = true
        action              = "hash"
        patterns            = [{ name = "Ticket", pattern = "T-[0-9]+" }]
        allow_email_domains = ["example.com"]
      }
    },
    {
      content_guard = {
        direction = "both"
        rulesets  = ["prompt_injection", "shell"]
        patterns  = [{ name = "Ticket", pattern = "T-[0-9]+" }]
        action    = "block"
      }
      on_error = { guardrail_blocked = { message = "Blocked.", format = "tool_result" } }
    },
    {
      validate_args = {
        rules = [
          { check = "starts_with", param = "title", value = "T" },
          { check = "one_of", param = "priority", values = ["low", "high"] },
          { check = "max_length", param = "title", max = 80 },
          { check = "matches", param = "title", pattern = "^[A-Z]" },
          { check = "condition", condition = "args.title != 'x'", message = "Not x." },
        ]
      }
      on_error = { validation_failed = { message = "Invalid.", format = "tool_result" } }
    },
    {
      set_args = {
        values = [
          { param = "priority", value = jsonencode("low"), mode = "default" },
          { param = "labels", value = jsonencode(["a", { b = 1 }]), mode = "override" },
        ]
      }
    },
    {
      transform = {
        source     = <<-EOT
          import { transform } from 'metorial/access'

          transform({ request: ({ args }) => args })
        EOT
        timeout_ms = 1000
        on_failure = "continue"
      }
      on_error = {
        code_error = { message = "Broken.", format = "inherit" }
      }
    },
    { trim_result = { max_chars = 5000, drop_fields = ["internal_notes"] } },
  ]

  everyone = {
    middleware = [
      {
        filter_tools = {
          show = [
            { type = "tool_annotation", annotation = "read_only" },
            { type = "tool_keys", keys = ["create_ticket"] },
            { type = "tool_regex", pattern = "^get_" },
          ]
          hide      = [{ type = "tool_keys", keys = ["delete_record"] }]
          condition = "tool.key != 'add'"
        }
      },
    ]
    providers = [
      { provider_setup_id = metorial_provider.first.id, middleware = [{ trim_result = { max_chars = 1000 } }] },
      { virtual_tools = "notes" },
    ]
  }

  audiences = [
    {
      key  = "engineering"
      name = "Engineering"
      middleware = [
        {
          filter_tools = {
            source     = <<-EOT
              import { filterTools } from 'metorial/tools'

              filterTools(({ tool }) => tool.readOnly)
            EOT
            timeout_ms = 1000
          }
        },
      ]
      providers = [{ provider_setup_id = metorial_provider.second.id, middleware = [{ trim_result = { max_chars = 2000 } }] }]
    },
  ]

  providers = [
    {
      provider_setup_id = metorial_provider.first.id
      label             = "First"
      tools = {
        type    = "filter"
        include = [{ type = "tool_keys", keys = ["echo", "create_ticket"] }, { type = "tool_regex", pattern = "^get_" }]
        exclude = [{ type = "tool_keys", keys = ["get_item"] }, { type = "tool_regex", pattern = "^x" }]
      }
      prompts = {
        type    = "filter"
        include = [{ type = "prompt_keys", keys = ["one"] }, { type = "prompt_regex", pattern = "^a" }]
        exclude = [{ type = "prompt_keys", keys = ["two"] }, { type = "prompt_regex", pattern = "^b" }]
      }
      resources = {
        type    = "filter"
        include = [{ type = "resource_uris", uris = ["file:///a"] }, { type = "resource_regex", pattern = "^a" }]
        exclude = [{ type = "resource_uris", uris = ["file:///b"] }, { type = "resource_regex", pattern = "^b" }]
      }
      overrides = {
        create_ticket = {
          name         = "file_ticket"
          description  = "Files a ticket"
          instructions = ["Ask first."]
          pinned_args  = jsonencode({ priority = "low" })
        }
      }
      middleware = [{ trim_result = { max_chars = 3000 } }]
      on_error = {
        provider_error = { message = "It failed.", format = "tool_result" }
        timeout        = { message = "Too slow.", format = "inherit" }
      }
    },
  ]

  virtual_tools = [
    {
      key        = "notes"
      label      = "Notes"
      source     = <<-EOT
        import { declareTool } from 'metorial/tools'
        import { z } from 'zod'

        declareTool({
          name: 'search_notes',
          description: 'Searches the notes.',
          input: z.object({ query: z.string() }),
          handle: ({ args }) => ({ results: [args.query] })
        })
      EOT
      timeout_ms = 2000
      providers  = [{ provider_setup_id = metorial_provider.first.id }]
      middleware = [{ trim_result = { max_chars = 4000 } }]
      on_error = {
        code_error = { message = "Broken.", format = "tool_result" }
        timeout    = { message = "Too slow.", format = "inherit" }
      }
    },
  ]

  guides = [
    {
      key       = "tickets"
      label     = "Tickets"
      title     = "How to file a ticket"
      summary   = "Read this first."
      text      = "Be short."
      agent     = false
      providers = [{ provider_setup_id = metorial_provider.first.id }, { virtual_tools = "notes" }]
    },
  ]

  skills = [
    {
      key       = "review"
      label     = "Review"
      skill_id  = var.skill
      agent     = true
      providers = [{ provider_setup_id = metorial_provider.first.id }, { virtual_tools = "notes" }]
    },
  ]
}
