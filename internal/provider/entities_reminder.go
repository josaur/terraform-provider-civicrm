package provider

// NewScheduledReminderResource manages scheduled reminders (ActionSchedule).
var NewScheduledReminderResource = newEntityResource(entitySpec{
	typeName:    "scheduled_reminder",
	entity:      "ActionSchedule",
	description: "Manages a CiviCRM scheduled reminder: an email or SMS sent relative to a date of an activity, event, membership or other record.",
	fields: []entityField{
		{name: "title", mode: modeRequired, description: "Title of the reminder."},
		{name: "name", mode: modeServerDefault, forceNew: true, description: "Machine name. Default: derived from the title."},
		{name: "mapping_id", mode: modeRequired, description: "What the reminder is about, e.g. \"activity_type\", \"event_type\", \"event_template\" or \"membership_type\"."},
		{name: "entity_value", kind: kindStringList, mode: modeRequired, description: "Values the reminder applies to, e.g. activity type or event type IDs."},
		{name: "entity_status", kind: kindStringList, description: "Statuses the reminder applies to."},

		{name: "start_action_date", mode: modeServerDefault, description: "Date field the timing refers to, e.g. \"activity_date_time\" or \"start_date\"."},
		{name: "start_action_condition", description: "\"before\" or \"after\"."},
		{name: "start_action_offset", kind: kindInt, mode: modeServerDefault, description: "Distance from the date, in start_action_unit."},
		{name: "start_action_unit", description: "\"hour\", \"day\", \"week\", \"month\" or \"year\"."},
		{name: "absolute_date", description: "Send on this date (YYYY-MM-DD) instead of relative to a record."},

		{name: "is_repeat", kind: kindBool, mode: modeServerDefault, description: "Whether the reminder repeats."},
		{name: "repetition_frequency_unit", description: "Unit of the repetition interval."},
		{name: "repetition_frequency_interval", kind: kindInt, mode: modeServerDefault, description: "Repeat every so many units."},
		{name: "end_action", description: "\"before\" or \"after\" end_date."},
		{name: "end_date", description: "Date field the end of the repetition refers to."},
		{name: "end_frequency_unit", description: "Unit of the end interval."},
		{name: "end_frequency_interval", kind: kindInt, mode: modeServerDefault, description: "Stop repeating so many units before or after end_date."},

		{name: "recipient", description: "Recipient role."},
		{name: "recipient_listing", kind: kindStringList, description: "Recipient role values."},
		{name: "limit_to", kind: kindInt, mode: modeServerDefault, description: "1 limits to the recipients, 2 adds them."},
		{name: "recipient_manual", kind: kindStringList, description: "Contact IDs that also receive the reminder."},
		{name: "group_id", kind: kindInt, description: "Group that also receives the reminder."},

		{name: "mode", mode: modeServerDefault, description: "\"Email\" (default), \"SMS\" or \"User_Preference\"."},
		{name: "from_name", description: "Sender name."},
		{name: "from_email", description: "Sender address."},
		{name: "subject", description: "Email subject. Tokens are allowed."},
		{name: "body_html", description: "HTML body. Tokens are allowed."},
		{name: "body_text", description: "Plain text body."},
		{name: "msg_template_id", kind: kindInt, description: "Message template the content was taken from."},
		{name: "sms_body_text", description: "SMS text."},
		{name: "sms_template_id", kind: kindInt, description: "Message template of the SMS."},
		{name: "sms_provider_id", kind: kindInt, description: "SMS provider."},

		{name: "record_activity", kind: kindBool, mode: modeServerDefault, description: "Whether to record an activity for each reminder sent."},
		{name: "is_active", kind: kindBool, mode: modeServerDefault, description: "Whether the reminder is active. Default: true."},
	},
})
