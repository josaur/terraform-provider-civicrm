resource "civicrm_dedupe_rule_group" "name_and_email" {
  contact_type = "Individual"
  title        = "Name and email"
  name         = "name_and_email"
  threshold    = 15
  used         = "General"
}
