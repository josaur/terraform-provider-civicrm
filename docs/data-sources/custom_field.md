---
page_title: "civicrm_custom_field Data Source - CiviCRM"
subcategory: ""
description: |-
  Fetches a CiviCRM custom field by the name of its group and its own name.
---

# civicrm_custom_field (Data Source)

Fetches a CiviCRM custom field by the name of its group and its own name.

## Example Usage

```terraform
data "civicrm_custom_field" "shirt_size" {
  custom_group_name = "volunteer_details"
  name              = "shirt_size"
}

output "shirt_size_column" {
  value = data.civicrm_custom_field.shirt_size.column_name
}
```

## Argument Reference

### Required

- `custom_group_name` (String) Machine name of the custom group.
- `name` (String) Machine name of the field.

## Attributes Reference

- `column_name` (String) Database column of the field.
- `custom_group_id` (Number) ID of the custom group.
- `data_type` (String) Data type.
- `html_type` (String) Form element type.
- `id` (Number) Unique ID.
- `is_active` (Boolean) Whether the field is active.
- `label` (String) Display label.
- `option_group_id` (Number) ID of the option group, for fields with options.
