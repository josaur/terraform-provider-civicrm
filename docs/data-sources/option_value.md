---
page_title: "civicrm_option_value Data Source - CiviCRM"
subcategory: ""
description: |-
  Fetches a CiviCRM option value by the name of its option group and its own name, e.g. an event type or an activity status.
---

# civicrm_option_value (Data Source)

Fetches a CiviCRM option value by the name of its option group and its own name, e.g. an event type or an activity status.

## Example Usage

```terraform
data "civicrm_option_value" "workshop" {
  option_group_name = "event_type"
  name              = "Workshop"
}

output "workshop_event_type_id" {
  value = data.civicrm_option_value.workshop.value
}
```

## Argument Reference

### Required

- `name` (String) Machine name of the option value.
- `option_group_name` (String) Machine name of the option group, e.g. `event_type`.

## Attributes Reference

- `id` (Number) Unique ID.
- `is_active` (Boolean) Whether the option value is active.
- `label` (String) Display label.
- `option_group_id` (Number) ID of the option group.
- `value` (String) Stored value. Records refer to the option by this, not by `id`.
