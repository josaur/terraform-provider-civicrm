data "civicrm_option_value" "workshop" {
  option_group_name = "event_type"
  name              = "Workshop"
}

output "workshop_event_type_id" {
  value = data.civicrm_option_value.workshop.value
}
