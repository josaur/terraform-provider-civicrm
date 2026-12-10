---
page_title: "civicrm_profile_field Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a field of a CiviCRM profile.
---

# civicrm_profile_field (Resource)

Manages a field of a CiviCRM profile.

## Example Usage

```terraform
resource "civicrm_profile_field" "first_name" {
  profile_id  = civicrm_profile.signup.id
  field_name  = "first_name"
  field_type  = "Individual"
  label       = "First Name"
  is_required = true
  weight      = 1
}

resource "civicrm_profile_field" "email" {
  profile_id = civicrm_profile.signup.id
  field_name = "email"
  field_type = "Contact"
  label      = "Email"
  weight     = 2

  depends_on = [civicrm_profile_field.first_name]
}
```

## Argument Reference

### Required

- `field_name` (String) Name of the field, e.g. "first_name", "email" or "custom_12".
- `profile_id` (Number) ID of the profile.
- `weight` (Number) Position in the profile: 1, 2, 3 and so on without gaps. Chain the fields with depends_on so they are created in this order.

### Optional

- `field_type` (String) Record type of the field, e.g. "Individual" or "Contact".
- `help_post` (String) Help text below the field.
- `help_pre` (String) Help text above the field.
- `in_selector` (Boolean) Whether the field is a column in listings.
- `is_active` (Boolean) Whether the field is active. Default: true.
- `is_required` (Boolean) Whether the field must be filled in.
- `is_searchable` (Boolean) Whether the field can be searched.
- `is_view` (Boolean) Whether the field is read only.
- `label` (String) Label of the field.
- `location_type_id` (Number) Location type for address, email and phone fields. Unset means primary.
- `phone_type_id` (Number) Phone type for phone fields.
- `visibility` (String) "User and User Admin Only" (default), "Public Pages" or "Public Pages and Listings".
- `website_type_id` (Number) Website type for website fields.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_profile_field.example 123
```
