---
page_title: "civicrm_group_contact Resource - CiviCRM"
subcategory: ""
description: |-
  Manages the membership of one contact in a static group, e.g. to put a service account into the group its permissions hang on. Not meant for managing members in bulk.
---

# civicrm_group_contact (Resource)

Manages the membership of one contact in a static group, e.g. to put a service account into the group its permissions hang on. Not meant for managing members in bulk.

## Example Usage

```terraform
variable "service_account_contact_id" {
  type        = number
  description = "Contact of an existing service account."
}

resource "civicrm_group" "api_readers" {
  name       = "api_readers"
  title      = "API readers"
  group_type = ["Access Control"]
}

resource "civicrm_group_contact" "service_account" {
  group_id   = civicrm_group.api_readers.id
  contact_id = var.service_account_contact_id
}
```

## Argument Reference

### Required

- `contact_id` (Number) ID of an existing contact.
- `group_id` (Number) ID of the group.

### Optional

- `status` (String) `Added`, `Pending` or `Removed`. Defaults to `Added`, so a membership removed outside Terraform is restored.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_group_contact.example 123
```
