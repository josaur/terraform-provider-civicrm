---
page_title: "civicrm_financial_type Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a CiviCRM financial type, the category that contributions, membership types and price fields are booked on. CiviCRM creates the related financial accounts itself.
---

# civicrm_financial_type (Resource)

Manages a CiviCRM financial type, the category that contributions, membership types and price fields are booked on. CiviCRM creates the related financial accounts itself.

## Example Usage

```terraform
resource "civicrm_financial_type" "course_fee" {
  name          = "course_fee"
  label         = "Course fee"
  description   = "Fees for courses"
  is_deductible = false
}
```

## Argument Reference

### Required

- `name` (String) Machine name.

### Optional

- `description` (String) Description.
- `is_active` (Boolean) Whether the type is active.
- `is_deductible` (Boolean) Whether contributions of this type are tax deductible.
- `is_reserved` (Boolean) Whether the type is reserved by the system.
- `label` (String) Display label. Defaults to the name.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_financial_type.example 123
```
