resource "civicrm_form_processor_action" "source" {
  form_processor_id = civicrm_form_processor.signup.id
  name              = "source"
  title             = "Set the source"
  type              = "SetValue"
  configuration     = jsonencode({ value = "website" })
}
