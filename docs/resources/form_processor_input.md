---
page_title: "civicrm_form_processor_input Resource - CiviCRM"
subcategory: ""
description: |-
  Manages an input field of a form processor.
---

# civicrm_form_processor_input (Resource)

Manages an input field of a form processor.

The extensions `form-processor` and `action-provider` must be installed.

## Example Usage

```terraform
resource "civicrm_form_processor_input" "email" {
  form_processor_id = civicrm_form_processor.signup.id
  name              = "email"
  title             = "Email"
  type              = "String"
  is_required       = true
}
```

## Argument Reference

### Required

- `form_processor_id` (Number) ID of the form processor.
- `name` (String) Name of the parameter.
- `title` (String) Title.
- `type` (String) Input type, e.g. "String", "Integer" or "Boolean".

### Optional

- `configuration` (String) Type specific configuration as JSON.
- `default_value` (String) Value used when the parameter is not given.
- `is_required` (Boolean) Whether the parameter must be given.
- `weight` (Number) Sort order.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_form_processor_input.example 123
```
