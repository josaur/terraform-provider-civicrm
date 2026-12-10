---
page_title: "civicrm_afform Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a FormBuilder form, search page or block (Afform in the API). For a form shipped by an extension, destroying the resource restores the shipped version.
---

# civicrm_afform (Resource)

Manages a FormBuilder form, search page or block (Afform in the API). For a form shipped by an extension, destroying the resource restores the shipped version.

## Example Usage

```terraform
# A public form that creates an individual
resource "civicrm_afform" "signup" {
  name         = "afformVolunteerSignup"
  title        = "Volunteer Sign-up"
  server_route = "civicrm/volunteer-signup"
  permission   = ["*always allow*"]
  is_public    = true

  layout = <<-EOT
    <af-form ctrl="afform">
      <af-entity data="{contact_type: 'Individual'}" type="Individual" name="Individual1" label="Individual 1" actions="{create: true, update: false}" security="FBAC" />
      <fieldset af-fieldset="Individual1" class="af-container">
        <af-field name="first_name" />
        <af-field name="last_name" />
      </fieldset>
      <button class="af-button btn btn-primary" ng-click="afform.submit()">Submit</button>
    </af-form>
  EOT
}
```

## Argument Reference

### Required

- `layout` (String) Layout as FormBuilder HTML.
- `name` (String) Machine name, e.g. "afformVolunteerSignup".
- `title` (String) Title.

### Optional

- `confirmation_message` (String) Message shown after submission.
- `create_submission` (Boolean) Whether submissions are logged.
- `description` (String) Description.
- `icon` (String) Icon class.
- `is_public` (Boolean) Whether the page uses the public theme.
- `permission` (List of String) Permissions required to use the form.
- `placement` (List of String) Places where the form is embedded, e.g. ["dashboard_dashlet"].
- `redirect` (String) Redirect URL after submission.
- `server_route` (String) Path under which the form is a page of its own, e.g. "civicrm/volunteer-signup".
- `submit_enabled` (Boolean) Whether submissions are accepted. Default: true.
- `type` (String) "form" (default), "search" or "block".

## Attributes Reference

- `id` (String) Same as name.

## Import

```shell
terraform import civicrm_afform.example afformVolunteerSignup
```
