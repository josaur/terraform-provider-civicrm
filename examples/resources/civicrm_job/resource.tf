resource "civicrm_job" "scheduled_reminders" {
  name          = "Send reminders every hour"
  api_entity    = "job"
  api_action    = "send_reminder"
  run_frequency = "Hourly"
  is_active     = true
}
