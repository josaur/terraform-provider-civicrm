resource "civicrm_form_processor" "signup" {
  title          = "Newsletter sign-up"
  name           = "newsletter_signup"
  is_active      = true
  output_handler = "OutputAllActionOutput"
}
