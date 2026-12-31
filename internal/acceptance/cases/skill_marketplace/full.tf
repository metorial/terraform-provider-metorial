name                     = "Terraform ${var.run}"
description              = "Made by the acceptance tests"
skill_configuration_id   = metorial_skill_configuration.first.id
repository_access_mode   = "default_branch"
force_merge_or_push      = true
merge_before_checks_pass = true
