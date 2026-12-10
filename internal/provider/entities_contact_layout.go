package provider

// NewContactLayoutResource manages layouts of the Contact Layout Editor
// extension (org.civicrm.contactlayout).
var NewContactLayoutResource = newEntityResource(entitySpec{
	typeName:    "contact_layout",
	entity:      "ContactLayout",
	description: "Manages a layout of the contact summary screen (Contact Layout Editor extension).",
	fields: []entityField{
		{name: "label", mode: modeRequired, description: "Name of the layout."},
		{name: "blocks", kind: kindJSON, mode: modeRequired, description: "JSON array of rows; each row is an array of columns; each column is an array of blocks such as {\"name\": \"core.ContactInfo\"}."},
		{name: "contact_type", description: "Only for this contact type."},
		{name: "contact_sub_type", kind: kindStringList, description: "Only for these contact subtypes."},
		{name: "groups", kind: kindStringList, description: "IDs of the groups whose members see this layout."},
		{name: "tabs", kind: kindJSON, description: "JSON array configuring the tabs."},
		{name: "settings", kind: kindJSON, description: "Further settings as JSON."},
		{name: "weight", kind: kindInt, mode: modeServerDefault, volatile: true, description: "Priority when several layouts match."},
	},
})
