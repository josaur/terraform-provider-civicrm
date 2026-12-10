package provider

var NewCustomGroupDataSource = newLookupDataSource(lookupSpec{
	typeName:    "custom_group",
	entity:      "CustomGroup",
	description: "Fetches a CiviCRM custom field group by name.",
	keys:        []lookupKey{{name: "name", apiName: "name", description: "Machine name of the custom group."}},
	fields: []entityField{
		{name: "title", kind: kindString, description: "Display title."},
		{name: "extends", kind: kindString, description: "Entity the group extends."},
		{name: "table_name", kind: kindString, description: "Database table of the group."},
		{name: "is_active", kind: kindBool, description: "Whether the group is active."},
	},
})

var NewCustomFieldDataSource = newLookupDataSource(lookupSpec{
	typeName:    "custom_field",
	entity:      "CustomField",
	description: "Fetches a CiviCRM custom field by the name of its group and its own name.",
	keys: []lookupKey{
		{name: "custom_group_name", apiName: "custom_group_id.name", description: "Machine name of the custom group."},
		{name: "name", apiName: "name", description: "Machine name of the field."},
	},
	fields: []entityField{
		{name: "custom_group_id", kind: kindInt, description: "ID of the custom group."},
		{name: "label", kind: kindString, description: "Display label."},
		{name: "data_type", kind: kindString, description: "Data type."},
		{name: "html_type", kind: kindString, description: "Form element type."},
		{name: "column_name", kind: kindString, description: "Database column of the field."},
		{name: "option_group_id", kind: kindInt, description: "ID of the option group, for fields with options."},
		{name: "is_active", kind: kindBool, description: "Whether the field is active."},
	},
})

var NewOptionValueDataSource = newLookupDataSource(lookupSpec{
	typeName:    "option_value",
	entity:      "OptionValue",
	description: "Fetches a CiviCRM option value by the name of its option group and its own name, e.g. an event type or an activity status.",
	keys: []lookupKey{
		{name: "option_group_name", apiName: "option_group_id.name", description: "Machine name of the option group, e.g. `event_type`."},
		{name: "name", apiName: "name", description: "Machine name of the option value."},
	},
	fields: []entityField{
		{name: "option_group_id", kind: kindInt, description: "ID of the option group."},
		{name: "value", kind: kindString, description: "Stored value. Records refer to the option by this, not by `id`."},
		{name: "label", kind: kindString, description: "Display label."},
		{name: "is_active", kind: kindBool, description: "Whether the option value is active."},
	},
})

var NewTagDataSource = newLookupDataSource(lookupSpec{
	typeName:    "tag",
	entity:      "Tag",
	description: "Fetches a CiviCRM tag or tagset by name.",
	keys:        []lookupKey{{name: "name", apiName: "name", description: "Name of the tag."}},
	fields: []entityField{
		{name: "label", kind: kindString, description: "Display label."},
		{name: "description", kind: kindString, description: "Description."},
		{name: "parent_id", kind: kindInt, description: "ID of the parent tag."},
		{name: "is_tagset", kind: kindBool, description: "Whether this is a tagset."},
	},
})

var NewFinancialTypeDataSource = newLookupDataSource(lookupSpec{
	typeName:    "financial_type",
	entity:      "FinancialType",
	description: "Fetches a CiviCRM financial type by name.",
	keys:        []lookupKey{{name: "name", apiName: "name", description: "Machine name of the financial type."}},
	fields: []entityField{
		{name: "label", kind: kindString, description: "Display label."},
		{name: "description", kind: kindString, description: "Description."},
		{name: "is_deductible", kind: kindBool, description: "Whether contributions of this type are tax deductible."},
		{name: "is_active", kind: kindBool, description: "Whether the financial type is active."},
	},
})

var NewUserContactDataSource = newLookupDataSource(lookupSpec{
	typeName:    "user_contact",
	entity:      "UFMatch",
	description: "Fetches the contact that belongs to a user account of the CMS (Drupal, WordPress, Standalone), e.g. to put a service account into a group.",
	keys:        []lookupKey{{name: "uf_id", apiName: "uf_id", kind: kindInt, description: "ID of the user in the CMS."}},
	fields: []entityField{
		{name: "contact_id", kind: kindInt, description: "ID of the CiviCRM contact."},
		{name: "uf_name", kind: kindString, description: "Name CiviCRM stores for the user, usually the e-mail address."},
	},
})
