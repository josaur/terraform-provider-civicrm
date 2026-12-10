data "civicrm_custom_group" "volunteer" {
  name = "volunteer_details"
}

resource "civicrm_acl" "edit_volunteer_details" {
  name         = "edit_volunteer_details"
  entity_id    = civicrm_acl_role.coordinators.value
  operation    = "Edit"
  object_table = "civicrm_custom_group"
  object_id    = data.civicrm_custom_group.volunteer.id
}

resource "civicrm_acl_role" "coordinators" {
  name  = "coordinators"
  label = "Coordinators"
}
