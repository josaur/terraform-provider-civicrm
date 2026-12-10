---
page_title: "civicrm_setting Resource - CiviCRM"
subcategory: ""
description: |-
  Manages one CiviCRM setting of the current domain. Destroying the resource reverts the setting to its default, not to the value it had before.
---

# civicrm_setting (Resource)

Manages one CiviCRM setting of the current domain. Destroying the resource reverts the setting to its default, not to the value it had before.

## Example Usage

```terraform
resource "civicrm_setting" "invoice_prefix" {
  name  = "invoice_prefix"
  value = jsonencode("INV_")
}

resource "civicrm_setting" "components" {
  name  = "enable_components"
  value = jsonencode(["CiviEvent", "CiviContribute", "CiviMember", "CiviMail", "CiviReport"])
}
```

## Argument Reference

### Required

- `name` (String) Name of the setting, as listed by the API `Setting.getFields`.
- `value` (String) Value as JSON, e.g. `jsonencode("INV_")`, `jsonencode(5)` or `jsonencode(["CiviEvent"])`.

## Attributes Reference

- `id` (String) Same as `name`.

## Import

```shell
terraform import civicrm_setting.example invoice_prefix
```
