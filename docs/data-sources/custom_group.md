---
page_title: "civicrm_custom_group Data Source - CiviCRM"
subcategory: ""
description: |-
  Fetches a CiviCRM custom field group by name.
---

# civicrm_custom_group (Data Source)

Fetches a CiviCRM custom field group by name.

## Example Usage

```terraform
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
```

## Argument Reference

### Required

- `name` (String) Machine name of the custom group.

## Attributes Reference

- `extends` (String) Entity the group extends.
- `id` (Number) Unique ID.
- `is_active` (Boolean) Whether the group is active.
- `table_name` (String) Database table of the group.
- `title` (String) Display title.
