---
page_title: "civicrm_user_contact Data Source - CiviCRM"
subcategory: ""
description: |-
  Fetches the contact that belongs to a user account of the CMS (Drupal, WordPress, Standalone), e.g. to put a service account into a group.
---

# civicrm_user_contact (Data Source)

Fetches the contact that belongs to a user account of the CMS (Drupal, WordPress, Standalone), e.g. to put a service account into a group.

## Example Usage

```terraform
# The user is managed by the josaur/drupal provider.
resource "drupal_user" "reporting" {
  name = "svc-reporting"
  mail = "svc-reporting@example.org"
}

data "civicrm_user_contact" "reporting" {
  uf_id = drupal_user.reporting.uid
}

resource "civicrm_group" "api_readers" {
  name  = "api_readers"
  title = "API readers"
}

resource "civicrm_group_contact" "reporting" {
  group_id   = civicrm_group.api_readers.id
  contact_id = data.civicrm_user_contact.reporting.contact_id
}
```

## Argument Reference

### Required

- `uf_id` (Number) ID of the user in the CMS.

## Attributes Reference

- `contact_id` (Number) ID of the CiviCRM contact.
- `id` (Number) Unique ID.
- `uf_name` (String) Name CiviCRM stores for the user, usually the e-mail address.
