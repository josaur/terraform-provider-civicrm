resource "civicrm_form_processor_input" "email" {
  form_processor_id = civicrm_form_processor.signup.id
  name              = "email"
  title             = "Email"
  type              = "String"
  is_required       = true
}
