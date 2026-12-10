---
page_title: "civicrm_job Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a CiviCRM scheduled job, which runs an API action periodically.
---

# civicrm_job (Resource)

Manages a CiviCRM scheduled job, which runs an API action periodically.

## Example Usage

```terraform
resource "civicrm_job" "scheduled_reminders" {
  name          = "Send reminders every hour"
  api_entity    = "job"
  api_action    = "send_reminder"
  run_frequency = "Hourly"
  is_active     = true
}
```

## Argument Reference

### Required

- `api_action` (String) APIv3 action to call, e.g. "geocode".
- `api_entity` (String) APIv3 entity to call, e.g. "job".
- `name` (String) Name of the job.

### Optional

- `description` (String) Description.
- `domain_id` (Number) Domain. Default: the current domain.
- `is_active` (Boolean) Whether the job is active.
- `parameters` (String) Parameters of the API call, one key=value pair per line.
- `run_frequency` (String) "Always", "Hourly", "Daily" (default), "Weekly", "Monthly" and others.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_job.example 123
```
