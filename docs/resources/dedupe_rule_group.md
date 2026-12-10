---
page_title: "civicrm_dedupe_rule_group Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a CiviCRM dedupe rule, which defines when two contacts count as duplicates. Add its criteria with civicrm_dedupe_rule.
---

# civicrm_dedupe_rule_group (Resource)

Manages a CiviCRM dedupe rule, which defines when two contacts count as duplicates. Add its criteria with civicrm_dedupe_rule.

## Example Usage

```terraform
resource "civicrm_dedupe_rule_group" "name_and_email" {
  contact_type = "Individual"
  title        = "Name and email"
  name         = "name_and_email"
  threshold    = 15
  used         = "General"
}
```

## Argument Reference

### Required

- `contact_type` (String) "Individual", "Organization" or "Household".
- `threshold` (Number) Total weight from which two contacts are duplicates.
- `title` (String) Title of the rule.
- `used` (String) "Unsupervised", "Supervised" or "General". Each contact type has exactly one unsupervised and one supervised rule.

### Optional

- `is_reserved` (Boolean) Whether the rule is reserved.
- `name` (String) Machine name. Default: derived from the title.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_dedupe_rule_group.example 123
```
