variable "service_account_contact_id" {
  type        = number
  description = "Contact of an existing service account."
}

resource "civicrm_group" "api_readers" {
  name       = "api_readers"
  title      = "API readers"
  group_type = ["Access Control"]
}

resource "civicrm_group_contact" "service_account" {
  group_id   = civicrm_group.api_readers.id
  contact_id = var.service_account_contact_id
}
