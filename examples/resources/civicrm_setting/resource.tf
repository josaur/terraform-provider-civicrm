resource "civicrm_setting" "invoice_prefix" {
  name  = "invoice_prefix"
  value = jsonencode("INV_")
}

resource "civicrm_setting" "components" {
  name  = "enable_components"
  value = jsonencode(["CiviEvent", "CiviContribute", "CiviMember", "CiviMail", "CiviReport"])
}
