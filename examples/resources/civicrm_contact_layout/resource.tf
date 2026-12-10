resource "civicrm_contact_layout" "volunteers" {
  label        = "Volunteers"
  contact_type = "Individual"
  groups       = [tostring(civicrm_group.volunteers.id)]

  # Rows, each with columns, each with blocks
  blocks = jsonencode([
    [
      [{ name = "core.ContactInfo" }, { name = "core.Email" }],
      [{ name = "core.Address" }],
    ],
  ])
}
