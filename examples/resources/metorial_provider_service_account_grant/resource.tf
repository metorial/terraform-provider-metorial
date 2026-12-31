resource "metorial_provider_service_account_grant" "engineering" {
  provider_setup_id  = metorial_provider.linear.id
  service_account_id = metorial_provider_service_account.linear.id
  consumer_group_id  = metorial_consumer_group.engineering.id
}
