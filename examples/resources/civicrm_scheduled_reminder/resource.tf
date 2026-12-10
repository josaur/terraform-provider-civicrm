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
