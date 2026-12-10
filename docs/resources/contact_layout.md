---
page_title: "civicrm_contact_layout Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a layout of the contact summary screen (Contact Layout Editor extension).
---

# civicrm_contact_layout (Resource)

Manages a layout of the contact summary screen (Contact Layout Editor extension).

The extension `org.civicrm.contactlayout` must be installed.

## Example Usage

```terraform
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
```

## Argument Reference

### Required

- `blocks` (String) JSON array of rows; each row is an array of columns; each column is an array of blocks such as {"name": "core.ContactInfo"}.
- `label` (String) Name of the layout.

### Optional

- `contact_sub_type` (List of String) Only for these contact subtypes.
- `contact_type` (String) Only for this contact type.
- `groups` (List of String) IDs of the groups whose members see this layout.
- `settings` (String) Further settings as JSON.
- `tabs` (String) JSON array configuring the tabs.
- `weight` (Number) Priority when several layouts match.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_contact_layout.example 123
```
