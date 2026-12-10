---
page_title: "civicrm_form_processor_action Resource - CiviCRM"
subcategory: ""
description: |-
  Manages an action that a form processor runs.
---

# civicrm_form_processor_action (Resource)

Manages an action that a form processor runs.

The extensions `form-processor` and `action-provider` must be installed.

## Example Usage

```terraform
resource "civicrm_form_processor_action" "source" {
  form_processor_id = civicrm_form_processor.signup.id
  name              = "source"
  title             = "Set the source"
  type              = "SetValue"
  configuration     = jsonencode({ value = "website" })
}
```

## Argument Reference

### Required

- `form_processor_id` (Number) ID of the form processor.
- `name` (String) Name of the action, used to refer to its output.
- `title` (String) Title.
- `type` (String) Action type of the Action Provider extension, e.g. "SetValue".

### Optional

- `condition_configuration` (String) Condition under which the action runs, as JSON.
- `configuration` (String) Action configuration as JSON.
- `delay` (String) Delay before the action runs.
- `mapping` (String) Mapping of parameters to inputs and earlier outputs, as JSON.
- `weight` (Number) Execution order.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_form_processor_action.example 123
```
