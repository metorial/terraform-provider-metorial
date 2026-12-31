---
page_title: "metorial_skill Resource"
subcategory: "Skills"
description: |-
  A skill is a reusable composition of provider and integration capabilities.
---


# metorial_skill

A skill is a reusable composition of provider and integration capabilities.

With `source_dir`, the folder decides about all files of the skill. If somebody edits one in the dashboard, the next plan names it, and applying that plan replaces it. A file that was edited after the plan is never replaced: the apply stops instead.

Without `source_dir`, the files are edited in the dashboard and Terraform never touches them.

## Example Usage

```terraform
# The folder has a SKILL.md and whatever else the skill needs

resource "metorial_skill" "release_notes" {
  name        = "Release Notes"
  description = "Writes release notes in our style"
  source_dir  = "${path.module}/skills/release-notes"
}

resource "metorial_skill_group" "engineering" {
  name      = "Engineering"
  skill_ids = [metorial_skill.release_notes.id]
}

# Without a folder, its files are edited in the dashboard

resource "metorial_skill" "onboarding" {
  name = "Onboarding"
}
```

## Schema

### Required

- `name` (String) Display name.

### Optional

- `client_description` (String) Client-facing description.
- `client_metadata` (Any) Custom data for the client-facing skill.
- `client_name` (String) Client-facing skill name. Defaults to `name`. Lowercase letters, numbers, and hyphens.
- `compatibility` (String) Compatibility notes for the skill.
- `description` (String) Free-text description.
- `license` (String) License terms for the skill.
- `metadata` (Map of String) Custom data to identify or organize the skill.
- `source_dir` (String) Folder with the files of the skill. It needs a `SKILL.md`. Left out are `.git`, `node_modules`, `.DS_Store`, `.env` files and what the Metorial CLI keeps there.

### Read-Only

- `id` (String) Unique ID.
- `slug` (String) URL-safe name, unique within the instance.
- `source_hash` (String) Hash of the files, so that a changed file shows up in the plan.

## Import

```terraform
import {
  to = metorial_skill.example
  id = "<id>"
}
```
