package provider

// NewProfileResource manages profiles (UFGroup in the API).
var NewProfileResource = newEntityResource(entitySpec{
	typeName:    "profile",
	entity:      "UFGroup",
	description: "Manages a CiviCRM profile, a set of fields used in forms and listings.",
	fields: []entityField{
		{name: "title", mode: modeRequired, description: "Title of the profile."},
		{name: "name", mode: modeServerDefault, forceNew: true, description: "Machine name. Default: derived from the title."},
		{name: "frontend_title", mode: modeServerDefault, description: "Title shown to the public."},
		{name: "description", description: "Description."},
		{name: "group_type", kind: kindStringList, mode: modeServerDefault, volatile: true, description: "Record types the profile is used for. CiviCRM updates it when fields are added."},
		{name: "help_pre", description: "Help text above the fields."},
		{name: "help_post", description: "Help text below the fields."},
		{name: "add_to_group_id", kind: kindInt, description: "Group that contacts are added to on submission."},
		{name: "limit_listings_group_id", kind: kindInt, description: "Only list contacts of this group."},
		{name: "post_url", description: "Redirect URL after submission."},
		{name: "cancel_url", description: "Redirect URL on cancel."},
		{name: "notify", description: "Email addresses notified of submissions."},
		{name: "submit_button_text", description: "Label of the submit button."},
		{name: "cancel_button_text", description: "Label of the cancel button."},
		{name: "add_cancel_button", kind: kindBool, mode: modeServerDefault, description: "Whether to show a cancel button."},
		{name: "add_captcha", kind: kindBool, mode: modeServerDefault, description: "Whether to show a CAPTCHA."},
		{name: "is_update_dupe", kind: kindBool, mode: modeServerDefault, description: "Whether to update a matching contact instead of creating a duplicate."},
		{name: "is_map", kind: kindBool, mode: modeServerDefault, description: "Whether listings link to a map."},
		{name: "is_edit_link", kind: kindBool, mode: modeServerDefault, description: "Whether listings link to the edit form."},
		{name: "is_uf_link", kind: kindBool, mode: modeServerDefault, description: "Whether listings link to the user account."},
		{name: "is_cms_user", kind: kindInt, mode: modeServerDefault, description: "User account creation: 0 none, 1 optional, 2 required."},
		{name: "is_active", kind: kindBool, mode: modeServerDefault, description: "Whether the profile is active. Default: true."},
		{name: "is_reserved", kind: kindBool, mode: modeServerDefault, description: "Whether the profile is reserved."},
	},
})

// NewProfileFieldResource manages the fields of a profile (UFField).
var NewProfileFieldResource = newEntityResource(entitySpec{
	typeName:    "profile_field",
	entity:      "UFField",
	description: "Manages a field of a CiviCRM profile.",
	fields: []entityField{
		{name: "profile_id", apiName: "uf_group_id", kind: kindInt, mode: modeRequired, forceNew: true, description: "ID of the profile."},
		{name: "field_name", mode: modeRequired, description: "Name of the field, e.g. \"first_name\", \"email\" or \"custom_12\"."},
		{name: "label", mode: modeServerDefault, description: "Label of the field."},
		{name: "field_type", mode: modeServerDefault, description: "Record type of the field, e.g. \"Individual\" or \"Contact\"."},
		// Required: CiviCRM puts a field without a weight first and renumbers the
		// others, which then never matches their configuration.
		{name: "weight", kind: kindInt, mode: modeRequired, description: "Position in the profile: 1, 2, 3 and so on without gaps. Chain the fields with depends_on so they are created in this order."},
		{name: "is_required", kind: kindBool, mode: modeServerDefault, description: "Whether the field must be filled in."},
		{name: "is_view", kind: kindBool, mode: modeServerDefault, description: "Whether the field is read only."},
		{name: "is_active", kind: kindBool, mode: modeServerDefault, description: "Whether the field is active. Default: true."},
		{name: "visibility", mode: modeServerDefault, description: "\"User and User Admin Only\" (default), \"Public Pages\" or \"Public Pages and Listings\"."},
		{name: "in_selector", kind: kindBool, mode: modeServerDefault, description: "Whether the field is a column in listings."},
		{name: "is_searchable", kind: kindBool, mode: modeServerDefault, description: "Whether the field can be searched."},
		{name: "location_type_id", kind: kindInt, description: "Location type for address, email and phone fields. Unset means primary."},
		{name: "phone_type_id", kind: kindInt, description: "Phone type for phone fields."},
		{name: "website_type_id", kind: kindInt, description: "Website type for website fields."},
		{name: "help_pre", description: "Help text above the field."},
		{name: "help_post", description: "Help text below the field."},
	},
})
