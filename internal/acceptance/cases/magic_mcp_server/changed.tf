name              = "Terraform ${var.run} renamed"
description       = "Another text"
metadata          = { team = "other" }
connector_id      = metorial_connector.second.id # with the next line
provider_setup_id = metorial_provider.second.id  # with the next line
auth_config_id    = metorial_provider_auth_config.second.id
