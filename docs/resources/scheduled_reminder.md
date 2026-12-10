---
page_title: "civicrm_scheduled_reminder Resource - CiviCRM"
subcategory: ""
description: |-
  Manages a CiviCRM scheduled reminder: an email or SMS sent relative to a date of an activity, event, membership or other record.
---

# civicrm_scheduled_reminder (Resource)

Manages a CiviCRM scheduled reminder: an email or SMS sent relative to a date of an activity, event, membership or other record.

## Example Usage

```terraform
# Email two days before a meeting (activity type 1) to the activity's targets
resource "civicrm_scheduled_reminder" "meeting" {
  title        = "Meeting reminder"
  mapping_id   = "activity_type"
  entity_value = ["1"]

  entity_status          = ["1"] # Scheduled
  recipient              = "3"   # Activity targets
  start_action_date      = "activity_date_time"
  start_action_condition = "before"
  start_action_offset    = 2
  start_action_unit      = "day"

  from_name  = "Team"
  from_email = "team@example.org"
  subject    = "Reminder: {activity.subject}"
  body_html  = "<p>Hello {contact.first_name}, see you soon.</p>"
}
```

## Argument Reference

### Required

- `entity_value` (List of String) Values the reminder applies to, e.g. activity type or event type IDs.
- `mapping_id` (String) What the reminder is about, e.g. "activity_type", "event_type", "event_template" or "membership_type".
- `title` (String) Title of the reminder.

### Optional

- `absolute_date` (String) Send on this date (YYYY-MM-DD) instead of relative to a record.
- `body_html` (String) HTML body. Tokens are allowed.
- `body_text` (String) Plain text body.
- `end_action` (String) "before" or "after" end_date.
- `end_date` (String) Date field the end of the repetition refers to.
- `end_frequency_interval` (Number) Stop repeating so many units before or after end_date.
- `end_frequency_unit` (String) Unit of the end interval.
- `entity_status` (List of String) Statuses the reminder applies to.
- `from_email` (String) Sender address.
- `from_name` (String) Sender name.
- `group_id` (Number) Group that also receives the reminder.
- `is_active` (Boolean) Whether the reminder is active. Default: true.
- `is_repeat` (Boolean) Whether the reminder repeats.
- `limit_to` (Number) 1 limits to the recipients, 2 adds them.
- `mode` (String) "Email" (default), "SMS" or "User_Preference".
- `msg_template_id` (Number) Message template the content was taken from.
- `name` (String) Machine name. Default: derived from the title.
- `recipient` (String) Recipient role.
- `recipient_listing` (List of String) Recipient role values.
- `recipient_manual` (List of String) Contact IDs that also receive the reminder.
- `record_activity` (Boolean) Whether to record an activity for each reminder sent.
- `repetition_frequency_interval` (Number) Repeat every so many units.
- `repetition_frequency_unit` (String) Unit of the repetition interval.
- `sms_body_text` (String) SMS text.
- `sms_provider_id` (Number) SMS provider.
- `sms_template_id` (Number) Message template of the SMS.
- `start_action_condition` (String) "before" or "after".
- `start_action_date` (String) Date field the timing refers to, e.g. "activity_date_time" or "start_date".
- `start_action_offset` (Number) Distance from the date, in start_action_unit.
- `start_action_unit` (String) "hour", "day", "week", "month" or "year".
- `subject` (String) Email subject. Tokens are allowed.

## Attributes Reference

- `id` (Number) Unique ID.

## Import

```shell
terraform import civicrm_scheduled_reminder.example 123
```
