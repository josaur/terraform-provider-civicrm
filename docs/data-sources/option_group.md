---
page_title: "civicrm_option_group Data Source - CiviCRM"
subcategory: ""
description: |-
  Fetches a CiviCRM OptionGroup by name.
---

# civicrm_option_group (Data Source)

Fetches a CiviCRM OptionGroup by name. Use it to add values to option groups that are owned by CiviCRM core or an extension, such as `civioffice_live_snippets`.

## Example Usage

```terraform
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
```

## Argument Reference

- `name` (String, Required) The machine name of the option group.

## Attributes Reference

- `id` (Number) The unique identifier of the option group.
- `title` (String) The display title.
- `description` (String) The description.
- `data_type` (String) The data type of the values.
- `is_active` (Boolean) Whether the option group is active.
- `is_reserved` (Boolean) Whether the option group is reserved.
