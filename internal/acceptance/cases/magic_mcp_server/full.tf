name              = "Terraform ${var.run}"
description       = "Made by the acceptance tests"
metadata          = { team = "core" }
connector_id      = metorial_connector.first.id
provider_setup_id = metorial_provider.first.id
auth_config_id    = metorial_provider_auth_config.first.id
