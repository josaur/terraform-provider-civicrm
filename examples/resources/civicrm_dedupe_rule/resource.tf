resource "civicrm_dedupe_rule" "email" {
  dedupe_rule_group_id = civicrm_dedupe_rule_group.name_and_email.id
  rule_table           = "civicrm_email"
  rule_field           = "email"
  rule_weight          = 10
}

resource "civicrm_dedupe_rule" "last_name" {
  dedupe_rule_group_id = civicrm_dedupe_rule_group.name_and_email.id
  rule_table           = "civicrm_contact"
  rule_field           = "last_name"
  rule_weight          = 5
}
