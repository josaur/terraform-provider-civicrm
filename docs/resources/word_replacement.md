---
page_title: "civicrm_word_replacement Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a CiviCRM word replacement, which changes text shown in the UI.
---

# civicrm_word_replacement (Resource)

Manages a CiviCRM word replacement, which changes text shown in the UI.

## Example Usage

```terraform
resource "civicrm_word_replacement" "member" {
  find_word    = "Contribution"
  replace_word = "Donation"
}
```

## Argument Reference

### Required

- `find_word` (String) Text to replace.
- `replace_word` (String) Replacement text.

### Optional

- `domain_id` (Number) Domain. Default: the current domain.
- `is_active` (Boolean) Whether the replacement is active. Default: true.
- `match_type` (String) "wildcardMatch" (default) or "exactMatch".

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_word_replacement.example 123
```
