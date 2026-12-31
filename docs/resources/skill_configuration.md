---
page_title: "metorial_skill_configuration Resource"
subcategory: "Skills"
description: |-
  A skill configuration is a profile controlling how skills execute.
---


# metorial_skill_configuration

A skill configuration is a profile controlling how skills execute.

## Example Usage

```terraform
resource "metorial_skill_configuration" "strict" {
  allow_scripts           = false
  allowed_file_extensions = [".md", ".txt"]
  security_review_policy  = "block"
}
```

## Schema

### Optional

- `allow_non_standard_directories` (Boolean) Allow skills to write outside the standard directories.
- `allow_scripts` (Boolean) Allow skills to run scripts.
- `allowed_file_extensions` (Set of String) File extensions skills may use, with the dot, such as `.md`.
- `security_review_policy` (String) How security reviews affect distribution: `warn` flags failing skills, `block` withholds them from syncs and exports. The strictest policy of all applicable configurations wins. One of `off`, `warn`, `block`.

### Read-Only

- `id` (String) Unique ID.

## Import

```terraform
import {
  to = metorial_skill_configuration.example
  id = "<id>"
}
```
