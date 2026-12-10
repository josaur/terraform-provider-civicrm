package provider

var NewGroupContactResource = newEntityResource(entitySpec{
	typeName:    "group_contact",
	entity:      "GroupContact",
	description: "Manages the membership of one contact in a static group, e.g. to put a service account into the group its permissions hang on. Not meant for managing members in bulk.",
	fields: []entityField{
		{name: "group_id", kind: kindInt, mode: modeRequired, forceNew: true, description: "ID of the group."},
		{name: "contact_id", kind: kindInt, mode: modeRequired, forceNew: true, description: "ID of an existing contact."},
		{name: "status", kind: kindString, defaultValue: "Added", description: "`Added`, `Pending` or `Removed`. Defaults to `Added`, so a membership removed outside Terraform is restored."},
	},
})
