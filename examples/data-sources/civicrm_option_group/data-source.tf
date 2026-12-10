# Add a value to an option group that belongs to CiviCRM or an extension
data "civicrm_option_group" "gender" {
  name = "gender"
}

resource "civicrm_option_value" "gender_unspecified" {
  option_group_id = data.civicrm_option_group.gender.id
  name            = "unspecified"
  label           = "Unspecified"
  value           = "100"
}
