package provider

// NewLocationTypeResource manages address, email and phone location types.
var NewLocationTypeResource = newEntityResource(entitySpec{
	typeName:    "location_type",
	entity:      "LocationType",
	description: "Manages a CiviCRM location type, such as Home or Work.",
	fields: []entityField{
		{name: "name", mode: modeRequired, description: "Machine name, without spaces."},
		{name: "display_name", mode: modeRequired, description: "Name shown in the UI."},
		{name: "vcard_name", description: "Name used in vCard exports."},
		{name: "description", description: "Description."},
		{name: "is_active", kind: kindBool, mode: modeServerDefault, description: "Whether the location type is active. Default: true."},
		{name: "is_default", kind: kindBool, mode: modeServerDefault, description: "Whether this is the default location type. Default: false."},
		{name: "is_reserved", kind: kindBool, mode: modeServerDefault, description: "Whether the location type is reserved. Default: false."},
	},
})

// NewWordReplacementResource manages replacements of UI strings.
var NewWordReplacementResource = newEntityResource(entitySpec{
	typeName:    "word_replacement",
	entity:      "WordReplacement",
	description: "Manages a CiviCRM word replacement, which changes text shown in the UI.",
	fields: []entityField{
		{name: "find_word", mode: modeRequired, description: "Text to replace."},
		{name: "replace_word", mode: modeRequired, description: "Replacement text."},
		{name: "match_type", mode: modeServerDefault, description: "\"wildcardMatch\" (default) or \"exactMatch\"."},
		{name: "is_active", kind: kindBool, mode: modeServerDefault, description: "Whether the replacement is active. Default: true."},
		{name: "domain_id", kind: kindInt, mode: modeServerDefault, description: "Domain. Default: the current domain."},
	},
})

// NewJobResource manages scheduled jobs.
var NewJobResource = newEntityResource(entitySpec{
	typeName:    "job",
	entity:      "Job",
	description: "Manages a CiviCRM scheduled job, which runs an API action periodically.",
	fields: []entityField{
		{name: "name", mode: modeRequired, description: "Name of the job."},
		{name: "api_entity", mode: modeRequired, description: "APIv3 entity to call, e.g. \"job\"."},
		{name: "api_action", mode: modeRequired, description: "APIv3 action to call, e.g. \"geocode\"."},
		{name: "run_frequency", mode: modeServerDefault, description: "\"Always\", \"Hourly\", \"Daily\" (default), \"Weekly\", \"Monthly\" and others."},
		{name: "parameters", description: "Parameters of the API call, one key=value pair per line."},
		{name: "description", description: "Description."},
		{name: "is_active", kind: kindBool, mode: modeServerDefault, description: "Whether the job is active."},
		{name: "domain_id", kind: kindInt, mode: modeServerDefault, description: "Domain. Default: the current domain."},
	},
})
