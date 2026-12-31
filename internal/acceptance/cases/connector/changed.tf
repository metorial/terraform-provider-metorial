name                             = "Terraform ${var.run} renamed"
description                      = "Another text"
metadata                         = { team = "other" }
personal_connection_availability = "disabled"

flow = {
  audiences = [
    { key = "sales", name = "Sales" },
    {
      key  = "engineering"
      name = "Engineering"
      middleware = [
        { rate_limit = { scope = "consumer", limit = 60, window_seconds = 60 } },
      ]
    },
  ]
}

provider_ids = [metorial_provider.first.id, metorial_provider.second.id]
