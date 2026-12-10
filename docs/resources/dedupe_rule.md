---
page_title: "civicrm_dedupe_rule Resource - CiviCRM"
subcategory: ""
description: |-
  Manages one criterion of a CiviCRM dedupe rule: a database field and its weight.
---

# civicrm_dedupe_rule (Resource)

Manages one criterion of a CiviCRM dedupe rule: a database field and its weight.

## Example Usage

```terraform
resource "civicrm_dedupe_rule" "email" {
  dedupe_rule_group_id = civicrm_dedupe_rule_group.name_and_email.id
  rule_table           = "civicrm_email"
  rule_field           = "email"
  rule_weight          = 10
}

resource "civicrm_dedupe_rule" "last_name" {
  dedupe_rule_group_id = civicrm_dedupe_rule_group.name_and_email.id
  rule_table           = "civicrm_contact"
  rule_field           = "last_name"
  rule_weight          = 5
}
```

## Argument Reference

### Required

- `dedupe_rule_group_id` (Number) ID of the dedupe rule group.
- `rule_field` (String) Column to compare, e.g. "last_name" or "email".
- `rule_table` (String) Database table, e.g. "civicrm_contact" or "civicrm_email".
- `rule_weight` (Number) Weight of a match.

### Optional

- `rule_length` (Number) Only compare this many leading characters.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_dedupe_rule.example 123
```
