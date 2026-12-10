---
page_title: "civicrm_eck_subtype Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a subtype of an Entity Construction Kit (ECK) entity type.
---

# civicrm_eck_subtype (Resource)

Manages a subtype of an ECK entity type. The entity type must have `has_subtypes = true`.

## Example Usage

```terraform
resource "civicrm_eck_subtype" "truck" {
  entity_type = civicrm_eck_entity_type.vehicle.name
  label       = "Truck"
}

# Custom fields that only apply to trucks
resource "civicrm_custom_group" "truck_details" {
  name                        = "truck_details"
  title                       = "Truck Details"
  extends                     = civicrm_eck_entity_type.vehicle.api_name
  extends_entity_column_value = [civicrm_eck_subtype.truck.value]
}
```

## Argument Reference

### Required

- `entity_type` (String) Name of the ECK entity type. Changing it replaces the subtype.
- `label` (String) Display label.

## Attributes Reference

- `id` (Number) The unique identifier of the subtype.
- `value` (String) Value assigned by CiviCRM. Use it in `extends_entity_column_value` of a `civicrm_custom_group`.
- `name` (String) Machine name assigned by CiviCRM.

## Import

```shell
terraform import civicrm_eck_subtype.example 123
```
