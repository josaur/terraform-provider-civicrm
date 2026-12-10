package provider

// NewDedupeRuleGroupResource manages dedupe rules ("rule groups" in the API).
var NewDedupeRuleGroupResource = newEntityResource(entitySpec{
	typeName:    "dedupe_rule_group",
	entity:      "DedupeRuleGroup",
	description: "Manages a CiviCRM dedupe rule, which defines when two contacts count as duplicates. Add its criteria with civicrm_dedupe_rule.",
	fields: []entityField{
		{name: "contact_type", mode: modeRequired, forceNew: true, description: "\"Individual\", \"Organization\" or \"Household\"."},
		{name: "title", mode: modeRequired, description: "Title of the rule."},
		{name: "name", mode: modeServerDefault, forceNew: true, description: "Machine name. Default: derived from the title."},
		{name: "threshold", kind: kindInt, mode: modeRequired, description: "Total weight from which two contacts are duplicates."},
		{name: "used", mode: modeRequired, description: "\"Unsupervised\", \"Supervised\" or \"General\". Each contact type has exactly one unsupervised and one supervised rule."},
		{name: "is_reserved", kind: kindBool, mode: modeServerDefault, description: "Whether the rule is reserved."},
	},
})

// NewDedupeRuleResource manages the criteria of a dedupe rule.
var NewDedupeRuleResource = newEntityResource(entitySpec{
	typeName:    "dedupe_rule",
	entity:      "DedupeRule",
	description: "Manages one criterion of a CiviCRM dedupe rule: a database field and its weight.",
	fields: []entityField{
		{name: "dedupe_rule_group_id", kind: kindInt, mode: modeRequired, forceNew: true, description: "ID of the dedupe rule group."},
		{name: "rule_table", mode: modeRequired, description: "Database table, e.g. \"civicrm_contact\" or \"civicrm_email\"."},
		{name: "rule_field", mode: modeRequired, description: "Column to compare, e.g. \"last_name\" or \"email\"."},
		{name: "rule_weight", kind: kindInt, mode: modeRequired, description: "Weight of a match."},
		{name: "rule_length", kind: kindInt, description: "Only compare this many leading characters."},
	},
})
