---
page_title: "civicrm_form_processor Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a form processor (Form Processor extension). Add its inputs and actions with civicrm_form_processor_input and civicrm_form_processor_action.
---

# civicrm_form_processor (Resource)

Manages a form processor (Form Processor extension). Add its inputs and actions with civicrm_form_processor_input and civicrm_form_processor_action.

The extensions `form-processor` and `action-provider` must be installed.

## Example Usage

```terraform
resource "civicrm_form_processor" "signup" {
  title          = "Newsletter sign-up"
  name           = "newsletter_signup"
  is_active      = true
  output_handler = "OutputAllActionOutput"
}
```

## Argument Reference

### Required

- `is_active` (Boolean) Whether the form processor is active.
- `output_handler` (String) How the response is built, e.g. "OutputAllActionOutput".
- `title` (String) Title.

### Optional

- `description` (String) Description.
- `enable_default_data` (Boolean) Whether default data can be retrieved.
- `name` (String) Machine name, used to call the form processor through the API. Default: derived from the title.
- `output_handler_configuration` (String) Configuration of the output handler as a JSON string.
- `permission` (String) Permission required to call the form processor.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_form_processor.example 123
```
