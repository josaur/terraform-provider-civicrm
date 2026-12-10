resource "civicrm_profile_field" "first_name" {
  profile_id  = civicrm_profile.signup.id
  field_name  = "first_name"
  field_type  = "Individual"
  label       = "First Name"
  is_required = true
  weight      = 1
}

resource "civicrm_profile_field" "email" {
  profile_id = civicrm_profile.signup.id
  field_name = "email"
  field_type = "Contact"
  label      = "Email"
  weight     = 2

  depends_on = [civicrm_profile_field.first_name]
}
