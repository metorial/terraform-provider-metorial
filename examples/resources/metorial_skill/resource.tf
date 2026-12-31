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
