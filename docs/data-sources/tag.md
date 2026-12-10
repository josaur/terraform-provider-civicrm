---
page_title: "civicrm_tag Data Source - CiviCRM"
subcategory: ""
description: |-
  Fetches a CiviCRM tag or tagset by name.
---

# civicrm_tag (Data Source)

Fetches a CiviCRM tag or tagset by name.

## Example Usage

```terraform
data "civicrm_tag" "volunteer" {
  name = "Volunteer"
}
```

## Argument Reference

### Required

- `name` (String) Name of the tag.

## Attributes Reference

- `description` (String) Description.
- `id` (Number) Unique ID.
- `is_tagset` (Boolean) Whether this is a tagset.
- `label` (String) Display label.
- `parent_id` (Number) ID of the parent tag.
