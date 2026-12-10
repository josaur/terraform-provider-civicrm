resource "civicrm_eck_entity_type" "vehicle" {
  name         = "Vehicle"
  label        = "Vehicle"
  icon         = "fa-car"
  has_subtypes = true
}
