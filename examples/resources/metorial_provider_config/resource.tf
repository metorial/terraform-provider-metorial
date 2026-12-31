resource "metorial_provider_config" "postgres" {
  provider_id = "postgres"
  name        = "Analytics"
  value       = { host = "db.acme.com", database = "analytics" }
}
