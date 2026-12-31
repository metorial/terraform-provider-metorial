---
page_title: "metorial_connector Resource"
subcategory: "Connectors"
description: |-
  A connector is what you offer people: one or more provider setups, who can use them, and the flow that shapes their tools. Accounts belong to the setups, so people connect once for every connector that has the same setup.
---


# metorial_connector

A connector is what you offer people: one or more provider setups, who can use them, and the flow that shapes their tools. Accounts belong to the setups, so people connect once for every connector that has the same setup.

## Example Usage

```terraform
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
```

## Schema

### Required

- `name` (String) Display name, at most 255 characters. Can’t be blank.
- `provider_ids` (List of String) IDs of the `metorial_provider` setups it offers. The order counts: the first one is the main one. Refers to [`metorial_provider`](provider.md).

### Optional

- `description` (String) Free-text description.
- `flow` (Object) Middleware and audiences. Left out, the flow isn’t managed: everybody with access gets every tool, or what was set up in the dashboard. Removing it later keeps the published flow. After an import, the first plan shows the defaults that the API filled in; **View as Code** in the dashboard gives a config with all of them. (see [below](#nestedatt--flow))
- `metadata` (Map of String) Custom data to identify or organize the connector.
- `personal_connection_availability` (String) Who can connect their own accounts. `granted` limits it to the consumer groups with a `metorial_connector_personal_connection_grant`. `disabled` needs a default service account that is available to everyone for each provider. One of `everyone`, `granted`, `disabled`.

### Read-Only

- `audience_ids` (Map of String) IDs of the audiences by key, also of those that were set up in the dashboard.
- `id` (String) Unique ID.

<a id="nestedatt--flow"></a>
### Nested Schema for `flow`

### Optional

- `adopt_audiences` (List of String) Keys of audiences that were removed earlier and come back. Their grants from back then apply again. The API doesn't return it, so changes from outside aren't noticed.
- `agent` (Object) What agents are told, and how they see errors. (see [below](#nestedatt--flow--agent))
- `audiences` (List of Object) Groups of people who get their own tools. The first one wins where two change the same tool differently. (see [below](#nestedatt--flow--audiences))
- `discard_draft` (Boolean) Replace changes from the dashboard that aren’t published. Without it, they stop the apply. The API doesn't return it, so changes from outside aren't noticed.
- `everyone` (Object) What everybody with access to the connector gets. Without it, only people in an audience get something. (see [below](#nestedatt--flow--everyone))
- `guides` (List of Object) Texts that agents read when they need them. (see [below](#nestedatt--flow--guides))
- `middleware` (List of Object) Runs for every call, in this order. (see [here](#nestedatt--flow--audiences--middleware))
- `providers` (List of Object) Settings that apply wherever a provider is used. Providers without an entry offer everything. (see [below](#nestedatt--flow--providers))
- `skills` (List of Object) Skills shared with the people who use the connector. (see [below](#nestedatt--flow--skills))
- `virtual_tools` (List of Object) Tools written in code. (see [below](#nestedatt--flow--virtual_tools))

<a id="nestedatt--flow--agent"></a>
### Nested Schema for `flow.agent`

### Optional

- `error_format` (String) `tool_result` returns errors as the result of the call, `protocol` as an MCP protocol error. Defaults to `tool_result`. One of `tool_result`, `protocol`.
- `instructions` (String) Instructions sent to every agent that connects.

<a id="nestedatt--flow--audiences"></a>
### Nested Schema for `flow.audiences`

### Required

- `key` (String) Name that identifies the audience for good. A new key is a new audience without grants.
- `name` (String) Display name. Renaming an audience keeps its grants.

### Optional

- `middleware` (List of Object) Runs for every call of these people, in this order. (see [below](#nestedatt--flow--audiences--middleware))
- `providers` (List of Object) Providers and virtual tools these people get. Defaults to all of the connector. (see [below](#nestedatt--flow--audiences--providers))

<a id="nestedatt--flow--audiences--middleware"></a>
### Nested Schema for `flow.audiences.middleware`

Exactly one of `access_check`, `rate_limit`, `redact_secrets`, `content_guard`, `validate_args`, `filter_tools`, `set_args`, `transform`, `trim_result`.

### Optional

- `access_check` (Object) Runs code that allows or denies a call. (see [below](#nestedatt--flow--audiences--middleware--access_check))
- `content_guard` (Object) Looks for dangerous content in calls or results. (see [below](#nestedatt--flow--audiences--middleware--content_guard))
- `filter_tools` (Object) Narrows the tools that people see. Use `show`, `hide` and `condition`, or code in `source`. (see [below](#nestedatt--flow--audiences--middleware--filter_tools))
- `key` (String) Name that identifies this entry when the config changes. Lowercase letters, digits, `_` and `-`. Defaults to its type.
- `label` (String) Name of the block in the dashboard.
- `on_error` (Object) What agents see instead of an error, by error code. (see [below](#nestedatt--flow--audiences--middleware--on_error))
- `rate_limit` (Object) Limits how many calls are made in a period of time. (see [below](#nestedatt--flow--audiences--middleware--rate_limit))
- `redact_secrets` (Object) Finds secrets and personal data in calls or results. (see [below](#nestedatt--flow--audiences--middleware--redact_secrets))
- `set_args` (Object) Sets arguments of a call. (see [below](#nestedatt--flow--audiences--middleware--set_args))
- `transform` (Object) Runs code that changes calls or results. (see [below](#nestedatt--flow--audiences--middleware--transform))
- `trim_result` (Object) Shortens results. (see [below](#nestedatt--flow--audiences--middleware--trim_result))
- `validate_args` (Object) Rejects calls whose arguments break a rule. (see [below](#nestedatt--flow--audiences--middleware--validate_args))
- `when` (String) CEL expression. The middleware only runs for calls where it is true.

<a id="nestedatt--flow--audiences--middleware--access_check"></a>
### Nested Schema for `flow.audiences.middleware.access_check`

### Required

- `source` (String) TypeScript that calls `checkAccess` from `metorial/access`.

### Optional

- `timeout_ms` (Number) Longest time the code runs, in milliseconds, from 100 to 30000.

<a id="nestedatt--flow--audiences--middleware--content_guard"></a>
### Nested Schema for `flow.audiences.middleware.content_guard`

### Required

- `rulesets` (List of String) Built-in checks to run.

### Optional

- `action` (String) `alert` only records the match. Defaults to `block`. One of `block`, `alert`.
- `direction` (String) What to check. Defaults to `request`. One of `request`, `result`, `both`.
- `patterns` (List of Object) Your own patterns to look for, at most 20. (see [below](#nestedatt--flow--audiences--middleware--content_guard--patterns))

<a id="nestedatt--flow--audiences--middleware--content_guard--patterns"></a>
### Nested Schema for `flow.audiences.middleware.content_guard.patterns`

### Required

- `name` (String) Name shown when the pattern matches.
- `pattern` (String) RE2 regular expression.

<a id="nestedatt--flow--audiences--middleware--filter_tools"></a>
### Nested Schema for `flow.audiences.middleware.filter_tools`

### Optional

- `condition` (String) CEL expression that has to be true to offer a tool.
- `hide` (List of Object) Tools matching one of these rules are never offered. (see [below](#nestedatt--flow--audiences--middleware--filter_tools--hide))
- `show` (List of Object) Only tools matching one of these rules are offered. (see [here](#nestedatt--flow--audiences--middleware--filter_tools--hide))
- `source` (String) TypeScript that calls `filterTools` from `metorial/tools`. Replaces `show`, `hide` and `condition`.
- `timeout_ms` (Number) Longest time the code runs, in milliseconds, from 100 to 30000.

<a id="nestedatt--flow--audiences--middleware--filter_tools--hide"></a>
### Nested Schema for `flow.audiences.middleware.filter_tools.hide`

### Required

- `type` (String) Kind of rule. One of `tool_keys`, `tool_categories`, `tool_regex`, `tool_annotation`.

### Optional

- `annotation` (String) Annotation that the tool has. One of `read_only`, `destructive`, `idempotent`, `open_world`.
- `keys` (List of String) Keys of the tools.
- `pattern` (String) RE2 regular expression.

<a id="nestedatt--flow--audiences--middleware--on_error"></a>
### Nested Schema for `flow.audiences.middleware.on_error`

### Optional

- `code_error` (Object) What agents see instead of the original error. Only with `transform`. (see [below](#nestedatt--flow--audiences--middleware--on_error--code_error))
- `guardrail_blocked` (Object) What agents see instead of the original error. Only with `redact_secrets`, `content_guard`. (see [below](#nestedatt--flow--audiences--middleware--on_error--guardrail_blocked))
- `rate_limited` (Object) What agents see instead of the original error. Only with `rate_limit`. (see [below](#nestedatt--flow--audiences--middleware--on_error--rate_limited))
- `validation_failed` (Object) What agents see instead of the original error. Only with `validate_args`. (see [below](#nestedatt--flow--audiences--middleware--on_error--validation_failed))

<a id="nestedatt--flow--audiences--middleware--on_error--code_error"></a>
### Nested Schema for `flow.audiences.middleware.on_error.code_error`

### Required

- `message` (String) Text for the agent. `{{error.message}}` is replaced with the original message.

### Optional

- `format` (String) `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`. One of `inherit`, `tool_result`, `protocol`.

<a id="nestedatt--flow--audiences--middleware--on_error--guardrail_blocked"></a>
### Nested Schema for `flow.audiences.middleware.on_error.guardrail_blocked`

### Required

- `message` (String) Text for the agent. `{{error.message}}` is replaced with the original message.

### Optional

- `format` (String) `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`. One of `inherit`, `tool_result`, `protocol`.

<a id="nestedatt--flow--audiences--middleware--on_error--rate_limited"></a>
### Nested Schema for `flow.audiences.middleware.on_error.rate_limited`

### Required

- `message` (String) Text for the agent. `{{error.message}}` is replaced with the original message.

### Optional

- `format` (String) `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`. One of `inherit`, `tool_result`, `protocol`.

<a id="nestedatt--flow--audiences--middleware--on_error--validation_failed"></a>
### Nested Schema for `flow.audiences.middleware.on_error.validation_failed`

### Required

- `message` (String) Text for the agent. `{{error.message}}` is replaced with the original message.

### Optional

- `format` (String) `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`. One of `inherit`, `tool_result`, `protocol`.

<a id="nestedatt--flow--audiences--middleware--rate_limit"></a>
### Nested Schema for `flow.audiences.middleware.rate_limit`

### Required

- `limit` (Number) Calls allowed per window, from 1 to 1,000,000.
- `scope` (String) What the limit counts: all calls together, or per consumer, per tool, or per consumer and tool. One of `integration`, `consumer`, `tool`, `consumer_tool`.
- `window_seconds` (Number) Length of the window in seconds, up to one day.

### Optional

- `count` (String) `writes` leaves out tools that are marked as read-only. Defaults to `all`. One of `all`, `writes`.
- `when_exceeded` (String) `wait` holds the call until there is room. Defaults to `reject`. One of `reject`, `wait`.

<a id="nestedatt--flow--audiences--middleware--redact_secrets"></a>
### Nested Schema for `flow.audiences.middleware.redact_secrets`

### Optional

- `action` (String) What happens to a match. `block` stops the call. Defaults to `mask`. One of `mask`, `hash`, `remove`, `block`.
- `allow_email_domains` (List of String) Email addresses of these domains are left alone.
- `direction` (String) What to check. Defaults to `request`. One of `request`, `result`, `both`.
- `patterns` (List of Object) Your own patterns to look for, at most 20. (see [here](#nestedatt--flow--audiences--middleware--content_guard--patterns))
- `pii` (Boolean) Finds personal data such as email addresses. Defaults to `false`.
- `secrets` (Boolean) Finds API keys, tokens and passwords. Defaults to `true`.

<a id="nestedatt--flow--audiences--middleware--set_args"></a>
### Nested Schema for `flow.audiences.middleware.set_args`

### Required

- `values` (List of Object) Arguments to set, at most 50. (see [below](#nestedatt--flow--audiences--middleware--set_args--values))

<a id="nestedatt--flow--audiences--middleware--set_args--values"></a>
### Nested Schema for `flow.audiences.middleware.set_args.values`

### Required

- `param` (String) Path of the argument.
- `value` (String) Value to set. Any JSON. Any value as JSON: `jsonencode(…)`.

### Optional

- `mode` (String) `default` only fills in arguments the agent left out. Defaults to `override`. One of `default`, `override`.

<a id="nestedatt--flow--audiences--middleware--transform"></a>
### Nested Schema for `flow.audiences.middleware.transform`

### Required

- `source` (String) TypeScript that calls `transform` from `metorial/access`.

### Optional

- `on_failure` (String) `continue` goes on with the unchanged call if the code fails. Defaults to `fail`. One of `fail`, `continue`.
- `timeout_ms` (Number) Longest time the code runs, in milliseconds, from 100 to 30000.

<a id="nestedatt--flow--audiences--middleware--trim_result"></a>
### Nested Schema for `flow.audiences.middleware.trim_result`

### Optional

- `drop_fields` (List of String) Fields to leave out of results.
- `max_chars` (Number) Longest result in characters, from 100 to 1,000,000. Defaults to 20,000.

<a id="nestedatt--flow--audiences--middleware--validate_args"></a>
### Nested Schema for `flow.audiences.middleware.validate_args`

### Required

- `rules` (List of Object) Rules that all have to hold, at most 50. (see [below](#nestedatt--flow--audiences--middleware--validate_args--rules))

<a id="nestedatt--flow--audiences--middleware--validate_args--rules"></a>
### Nested Schema for `flow.audiences.middleware.validate_args.rules`

### Required

- `check` (String) Kind of rule. One of `starts_with`, `not_contains`, `one_of`, `max_length`, `matches`, `condition`.

### Optional

- `condition` (String) CEL expression that has to be true.
- `max` (Number) Longest allowed value in characters.
- `message` (String) Text the agent gets when the rule is broken.
- `param` (String) Path of the argument.
- `pattern` (String) RE2 regular expression the value has to match.
- `value` (String) Text to compare with.
- `values` (List of String) Allowed values.

<a id="nestedatt--flow--audiences--providers"></a>
### Nested Schema for `flow.audiences.providers`

### Optional

- `middleware` (List of Object) Runs for calls of these people to this provider, in this order. (see [here](#nestedatt--flow--audiences--middleware))
- `provider_setup_id` (String) ID of the `metorial_provider` setup. Refers to [`metorial_provider`](provider.md).
- `virtual_tools` (String) Key of an entry in `virtual_tools`, instead of a provider.

<a id="nestedatt--flow--everyone"></a>
### Nested Schema for `flow.everyone`

### Optional

- `middleware` (List of Object) Runs for every call of these people, in this order. (see [here](#nestedatt--flow--audiences--middleware))
- `providers` (List of Object) Providers and virtual tools these people get. Defaults to all of the connector. (see [here](#nestedatt--flow--audiences--providers))

<a id="nestedatt--flow--guides"></a>
### Nested Schema for `flow.guides`

### Required

- `text` (String) Text that agents get when they open the guide.
- `title` (String) Title that agents see in the list of guides.

### Optional

- `agent` (Boolean) Also for every agent. Defaults to `true` without `providers`.
- `key` (String) Name that identifies the guide. Defaults to one made of its title.
- `label` (String) Name of the block in the dashboard.
- `providers` (List of Object) Only for agents that have one of these. Defaults to every agent. (see [below](#nestedatt--flow--guides--providers))
- `summary` (String) What the guide helps with. Agents see it before they open the guide.

<a id="nestedatt--flow--guides--providers"></a>
### Nested Schema for `flow.guides.providers`

### Optional

- `provider_setup_id` (String) ID of the `metorial_provider` setup. Refers to [`metorial_provider`](provider.md).
- `virtual_tools` (String) Key of an entry in `virtual_tools`, instead of a provider.

<a id="nestedatt--flow--providers"></a>
### Nested Schema for `flow.providers`

### Optional

- `label` (String) Name of the block in the dashboard.
- `middleware` (List of Object) Runs for every call to this provider, in this order. (see [here](#nestedatt--flow--audiences--middleware))
- `on_error` (Object) What agents see instead of an error, by error code. (see [below](#nestedatt--flow--providers--on_error))
- `overrides` (Map of Object) Changes to single tools, by tool key. (see [below](#nestedatt--flow--providers--overrides))
- `prompts` (Object) Prompts to offer. Defaults to all of them. (see [below](#nestedatt--flow--providers--prompts))
- `provider_setup_id` (String) ID of the `metorial_provider` setup. Refers to [`metorial_provider`](provider.md).
- `resources` (Object) Resources to offer. Defaults to all of them. (see [below](#nestedatt--flow--providers--resources))
- `tools` (Object) Tools to offer. Defaults to all of them. (see [below](#nestedatt--flow--providers--tools))

<a id="nestedatt--flow--providers--on_error"></a>
### Nested Schema for `flow.providers.on_error`

### Optional

- `provider_error` (Object) What agents see instead of the original error. (see [below](#nestedatt--flow--providers--on_error--provider_error))
- `timeout` (Object) What agents see instead of the original error. (see [below](#nestedatt--flow--providers--on_error--timeout))

<a id="nestedatt--flow--providers--on_error--provider_error"></a>
### Nested Schema for `flow.providers.on_error.provider_error`

### Required

- `message` (String) Text for the agent. `{{error.message}}` is replaced with the original message.

### Optional

- `format` (String) `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`. One of `inherit`, `tool_result`, `protocol`.

<a id="nestedatt--flow--providers--on_error--timeout"></a>
### Nested Schema for `flow.providers.on_error.timeout`

### Required

- `message` (String) Text for the agent. `{{error.message}}` is replaced with the original message.

### Optional

- `format` (String) `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`. One of `inherit`, `tool_result`, `protocol`.

<a id="nestedatt--flow--providers--overrides"></a>
### Nested Schema for `flow.providers.overrides`

### Optional

- `description` (String) Description that agents see instead of the original one.
- `instructions` (List of String) Notes added to the description of the tool, at most 10.
- `name` (String) Name that agents see instead of the original one.
- `pinned_args` (String) Arguments with a fixed value. Agents neither see nor set them. Any value as JSON: `jsonencode(…)`.

<a id="nestedatt--flow--providers--prompts"></a>
### Nested Schema for `flow.providers.prompts`

### Required

- `type` (String) `filter` offers what the rules pick. One of `all`, `none`, `filter`.

### Optional

- `exclude` (List of Object) Leaves out what matches one of these rules. (see [below](#nestedatt--flow--providers--prompts--exclude))
- `include` (List of Object) Offers what matches one of these rules. (see [here](#nestedatt--flow--providers--prompts--exclude))

<a id="nestedatt--flow--providers--prompts--exclude"></a>
### Nested Schema for `flow.providers.prompts.exclude`

### Required

- `type` (String) Kind of rule. One of `prompt_keys`, `prompt_regex`.

### Optional

- `keys` (List of String) Keys of the prompts.
- `pattern` (String) RE2 regular expression.

<a id="nestedatt--flow--providers--resources"></a>
### Nested Schema for `flow.providers.resources`

### Required

- `type` (String) `filter` offers what the rules pick. One of `all`, `none`, `filter`.

### Optional

- `exclude` (List of Object) Leaves out what matches one of these rules. (see [below](#nestedatt--flow--providers--resources--exclude))
- `include` (List of Object) Offers what matches one of these rules. (see [here](#nestedatt--flow--providers--resources--exclude))

<a id="nestedatt--flow--providers--resources--exclude"></a>
### Nested Schema for `flow.providers.resources.exclude`

### Required

- `type` (String) Kind of rule. One of `resource_regex`, `resource_uris`.

### Optional

- `pattern` (String) RE2 regular expression.
- `uris` (List of String) URIs of the resources.

<a id="nestedatt--flow--providers--tools"></a>
### Nested Schema for `flow.providers.tools`

### Required

- `type` (String) `filter` offers what the rules pick. One of `all`, `none`, `filter`.

### Optional

- `exclude` (List of Object) Leaves out what matches one of these rules. (see [below](#nestedatt--flow--providers--tools--exclude))
- `include` (List of Object) Offers what matches one of these rules. (see [here](#nestedatt--flow--providers--tools--exclude))

<a id="nestedatt--flow--providers--tools--exclude"></a>
### Nested Schema for `flow.providers.tools.exclude`

### Required

- `type` (String) Kind of rule. One of `tool_keys`, `tool_categories`, `tool_regex`.

### Optional

- `keys` (List of String) Keys of the tools.
- `pattern` (String) RE2 regular expression.

<a id="nestedatt--flow--skills"></a>
### Nested Schema for `flow.skills`

### Required

- `skill_id` (String) Skill to share. Refers to [`metorial_skill`](skill.md).

### Optional

- `agent` (Boolean) Also for every agent. Defaults to `true` without `providers`.
- `key` (String) Name that identifies the entry. Defaults to `skill`.
- `label` (String) Name of the block in the dashboard.
- `providers` (List of Object) Only for agents that have one of these. Defaults to every agent. (see [here](#nestedatt--flow--guides--providers))

<a id="nestedatt--flow--virtual_tools"></a>
### Nested Schema for `flow.virtual_tools`

### Required

- `key` (String) Name that identifies the entry and that `providers` refers to.
- `source` (String) TypeScript that calls `declareTool` from `metorial/tools`.

### Optional

- `label` (String) Name of the block in the dashboard.
- `middleware` (List of Object) Runs for every call to these tools, in this order. (see [here](#nestedatt--flow--audiences--middleware))
- `on_error` (Object) What agents see instead of an error, by error code. (see [below](#nestedatt--flow--virtual_tools--on_error))
- `providers` (List of Object) Providers whose tools the code can call. Defaults to none. (see [below](#nestedatt--flow--virtual_tools--providers))
- `timeout_ms` (Number) Longest time the code runs, in milliseconds, from 100 to 30000.

<a id="nestedatt--flow--virtual_tools--on_error"></a>
### Nested Schema for `flow.virtual_tools.on_error`

### Optional

- `code_error` (Object) What agents see instead of the original error. (see [below](#nestedatt--flow--virtual_tools--on_error--code_error))
- `timeout` (Object) What agents see instead of the original error. (see [here](#nestedatt--flow--providers--on_error--timeout))

<a id="nestedatt--flow--virtual_tools--on_error--code_error"></a>
### Nested Schema for `flow.virtual_tools.on_error.code_error`

### Required

- `message` (String) Text for the agent. `{{error.message}}` is replaced with the original message.

### Optional

- `format` (String) `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`. One of `inherit`, `tool_result`, `protocol`.

<a id="nestedatt--flow--virtual_tools--providers"></a>
### Nested Schema for `flow.virtual_tools.providers`

### Optional

- `provider_setup_id` (String) ID of the `metorial_provider` setup. Refers to [`metorial_provider`](provider.md).

## Import

```terraform
import {
  to = metorial_connector.example
  id = "<id>"
}
```
