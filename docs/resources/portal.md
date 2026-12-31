---
page_title: "metorial_portal Resource"
subcategory: "Portals"
description: |-
  A portal is a branded catalog of connectors and skills for the people you share them with. Each portal has its own people, groups and access rules.
---


# metorial_portal

A portal is a branded catalog of connectors and skills for the people you share them with. Each portal has its own people, groups and access rules.

## Example Usage

```terraform
resource "metorial_portal" "main" {
  name        = "Acme"
  description = "Tools and skills for everybody at Acme."
}
```

## Schema

### Required

- `name` (String) Display name.

### Optional

- `allow_client_tool_mode` (Boolean) Whether clients can choose another mode for their connection by adding `?tool_mode=<mode>` to the connection URL. Defaults to `true`.
- `allow_consumer_ai_requests` (Boolean) Whether consumers can see and flag their own AI gateway requests on the portal, including prompts and answers while those are stored. Defaults to `false`.
- `allow_consumer_skill_authoring` (Boolean) Whether consumers can create skills on the portal.
- `allow_consumer_skill_publishing` (Boolean) Whether consumers can publish skills on the portal.
- `allowed_redirect_url_filters` (List of Object) Redirect URL patterns consumers may return to after signing in. Defaults to `[]`. (see [below](#nestedatt--allowed_redirect_url_filters))
- `description` (String) Free-text description.
- `session_expiry_time_in_seconds` (Number) How long consumer sessions stay valid, in seconds.
- `skill_configuration` (Object) Skill settings for the portal. (see [below](#nestedatt--skill_configuration))
- `tool_mode` (String) `tools` lists every tool. `hybrid_readonly` and `hybrid` also list tools to search tools and run code; code can call read-only tools or every tool. `code` lists only the search and code tools. Defaults to `hybrid_readonly`. One of `tools`, `hybrid_readonly`, `hybrid`, `code`.

### Read-Only

- `id` (String) Unique ID.
- `magic_mcp_url` (String) The MCP connection URL for the portal.
- `slug` (String) URL-safe name, unique across Metorial.
- `urls` (List of Object) Addresses consumers open the portal at. (see [below](#nestedatt--urls))

<a id="nestedatt--allowed_redirect_url_filters"></a>
### Nested Schema for `allowed_redirect_url_filters`

### Required

- `url` (String) A redirect URL pattern consumers may return to after signing in.

<a id="nestedatt--skill_configuration"></a>
### Nested Schema for `skill_configuration`

### Optional

- `allow_non_standard_directories` (Boolean) Whether skills can use directories outside the standard layout.
- `allow_scripts` (Boolean) Whether skills on the portal can run scripts.
- `allowed_file_extensions` (List of String) File extensions skills on the portal can use, with the dot, such as `.md`.

<a id="nestedatt--urls"></a>
### Nested Schema for `urls`

### Read-Only

- `type` (String) `namespace` for namespace-specific URLs, `default` otherwise.
- `url` (String) Where consumers open the portal.

## Import

```terraform
import {
  to = metorial_portal.example
  id = "<id>"
}
```
