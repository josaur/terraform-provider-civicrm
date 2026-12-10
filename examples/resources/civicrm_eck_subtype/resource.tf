resource "civicrm_eck_subtype" "truck" {
  entity_type = civicrm_eck_entity_type.vehicle.name
  label       = "Truck"
}

# Custom fields that only apply to trucks
resource "civicrm_custom_group" "truck_details" {
  name                        = "truck_details"
  title                       = "Truck Details"
  extends                     = civicrm_eck_entity_type.vehicle.api_name
  extends_entity_column_value = [civicrm_eck_subtype.truck.value]
}
