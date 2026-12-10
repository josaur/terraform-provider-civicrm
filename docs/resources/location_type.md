---
page_title: "civicrm_location_type Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a CiviCRM location type, such as Home or Work.
---

# civicrm_location_type (Resource)

Manages a CiviCRM location type, such as Home or Work.

## Example Usage

```terraform
resource "civicrm_location_type" "site" {
  name         = "Site"
  display_name = "Site"
  description  = "Address of a project site"
}
```

## Argument Reference

### Required

- `display_name` (String) Name shown in the UI.
- `name` (String) Machine name, without spaces.

### Optional

- `description` (String) Description.
- `is_active` (Boolean) Whether the location type is active. Default: true.
- `is_default` (Boolean) Whether this is the default location type. Default: false.
- `is_reserved` (Boolean) Whether the location type is reserved. Default: false.
- `vcard_name` (String) Name used in vCard exports.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_location_type.example 123
```
