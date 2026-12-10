---
page_title: "civicrm_financial_type Data Source - CiviCRM"
subcategory: ""
description: |-
  Fetches a CiviCRM financial type by name.
---

# civicrm_financial_type (Data Source)

Fetches a CiviCRM financial type by name.

## Example Usage

```terraform
data "civicrm_financial_type" "donation" {
  name = "Donation"
}
```

## Argument Reference

### Required

- `name` (String) Machine name of the financial type.

## Attributes Reference

- `description` (String) Description.
- `id` (Number) Unique ID.
- `is_active` (Boolean) Whether the financial type is active.
- `is_deductible` (Boolean) Whether contributions of this type are tax deductible.
- `label` (String) Display label.
