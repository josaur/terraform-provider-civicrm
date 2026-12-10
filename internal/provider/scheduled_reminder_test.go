package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func reminderConfig(title, offset, extra string) string {
	return `
resource "civicrm_scheduled_reminder" "test" {
  title        = "` + title + `"
  name         = "tf_acc_reminder"
  mapping_id   = "activity_type"
  entity_value = ["1"]

  entity_status          = ["1"]
  recipient              = "3"
  start_action_date      = "activity_date_time"
  start_action_condition = "before"
  start_action_offset    = ` + offset + `
  start_action_unit      = "day"

  subject   = "Reminder: {activity.subject}"
  body_html = "<p>Hello {contact.first_name}</p>"
  is_active = false
` + extra + `
}
`
}

func TestAccScheduledReminder(t *testing.T) {
	const addr = "civicrm_scheduled_reminder.test"
	testEntityLifecycle(t, "ActionSchedule", "civicrm_scheduled_reminder",
		reminderConfig("TF Acc Reminder", "2", `  from_name  = "CRM"
  from_email = "crm@example.org"`),
		reminderConfig("TF Acc Reminder Renamed", "3", `  is_repeat                     = true
  repetition_frequency_unit     = "day"
  repetition_frequency_interval = 1
  end_frequency_unit            = "week"
  end_frequency_interval        = 1
  end_action                    = "after"
  end_date                      = "activity_date_time"`),
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(addr, "mode", "Email"),
			resource.TestCheckResourceAttr(addr, "entity_value.0", "1"),
		),
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckNoResourceAttr(addr, "from_email"),
			checkEntityAttr(t, "ActionSchedule", addr, "id", "title", "TF Acc Reminder Renamed"),
			checkEntityAttr(t, "ActionSchedule", addr, "id", "start_action_offset", "3"),
		))
}
