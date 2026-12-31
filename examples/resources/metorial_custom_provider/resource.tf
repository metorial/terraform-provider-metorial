# A remote MCP server

resource "metorial_custom_provider" "crm" {
  name   = "Acme CRM"
  remote = { url = "https://mcp.acme.com", protocol = "streamable_http" }
}

resource "metorial_provider" "crm" {
  provider_id = metorial_custom_provider.crm.provider_id
  name        = "Acme CRM"
}

# A function

variable "billing_api_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "metorial_custom_provider" "billing" {
  name = "Billing"
  function = {
    runtime     = { identifier = "nodejs", version = "24.x" }
    source_dir  = "./billing-mcp"
    env         = { API_KEY = var.billing_api_key } # never in state
    env_version = 1                                 # raise it to send new values
  }
}
