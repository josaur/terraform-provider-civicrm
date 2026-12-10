---
page_title: "civicrm_profile Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a CiviCRM profile, a set of fields used in forms and listings.
---

# civicrm_profile (Resource)

Manages a CiviCRM profile, a set of fields used in forms and listings.

## Example Usage

```terraform
resource "civicrm_profile" "signup" {
  title       = "Volunteer Sign-up"
  name        = "volunteer_signup"
  description = "Contact details of new volunteers"
}
```

## Argument Reference

### Required

- `title` (String) Title of the profile.

### Optional

- `add_cancel_button` (Boolean) Whether to show a cancel button.
- `add_captcha` (Boolean) Whether to show a CAPTCHA.
- `add_to_group_id` (Number) Group that contacts are added to on submission.
- `cancel_button_text` (String) Label of the cancel button.
- `cancel_url` (String) Redirect URL on cancel.
- `description` (String) Description.
- `frontend_title` (String) Title shown to the public.
- `group_type` (List of String) Record types the profile is used for. CiviCRM updates it when fields are added.
- `help_post` (String) Help text below the fields.
- `help_pre` (String) Help text above the fields.
- `is_active` (Boolean) Whether the profile is active. Default: true.
- `is_cms_user` (Number) User account creation: 0 none, 1 optional, 2 required.
- `is_edit_link` (Boolean) Whether listings link to the edit form.
- `is_map` (Boolean) Whether listings link to a map.
- `is_reserved` (Boolean) Whether the profile is reserved.
- `is_uf_link` (Boolean) Whether listings link to the user account.
- `is_update_dupe` (Boolean) Whether to update a matching contact instead of creating a duplicate.
- `limit_listings_group_id` (Number) Only list contacts of this group.
- `name` (String) Machine name. Default: derived from the title.
- `notify` (String) Email addresses notified of submissions.
- `post_url` (String) Redirect URL after submission.
- `submit_button_text` (String) Label of the submit button.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_profile.example 123
```
