---
page_title: "civicrm_eck_entity_type Resource - CiviCRM"
subcategory: ""
description: |-
  Manages an entity type of the Entity Construction Kit (ECK) extension.
---

# civicrm_eck_entity_type (Resource)

Manages an entity type of the [Entity Construction Kit](https://github.com/systopia/de.systopia.eck) (ECK). The extension `de.systopia.eck` must be installed.

~> **Warning:** Deleting an entity type also deletes all its entities, subtypes and custom groups. Changing `name` replaces the type and therefore deletes them too. Setting `has_subtypes` to `false` deletes the subtypes.

## Example Usage

```terraform
resource "civicrm_eck_entity_type" "vehicle" {
  name         = "Vehicle"
  label        = "Vehicle"
  icon         = "fa-car"
  has_subtypes = true
}
```

## Argument Reference

### Required

- `name` (String) Machine name: letters, digits and underscores, at most 53 characters. Changing it replaces the type.
- `label` (String) Display label.

### Optional

- `icon` (String) Icon class, e.g. `fa-car`.
- `has_subtypes` (Boolean) Whether the type has subtypes. Default: `false`.
- `in_recent` (Boolean) Whether entities show up in the recent items list. Default: `true`.

## Attributes Reference

- `id` (Number) The unique identifier of the entity type.
- `api_name` (String) API entity name (`Eck_<name>`). Use it as `extends` of a `civicrm_custom_group`.
- `table_name` (String) Database table of the entity type.

## Import

```shell
terraform import civicrm_eck_entity_type.example 1
```
