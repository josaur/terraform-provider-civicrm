data "civicrm_custom_field" "shirt_size" {
  custom_group_name = "volunteer_details"
  name              = "shirt_size"
}

output "shirt_size_column" {
  value = data.civicrm_custom_field.shirt_size.column_name
}
