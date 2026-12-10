package provider

var NewFinancialTypeResource = newEntityResource(entitySpec{
	typeName:    "financial_type",
	entity:      "FinancialType",
	description: "Manages a CiviCRM financial type, the category that contributions, membership types and price fields are booked on. CiviCRM creates the related financial accounts itself.",
	fields: []entityField{
		{name: "name", kind: kindString, mode: modeRequired, description: "Machine name."},
		{name: "label", kind: kindString, mode: modeServerDefault, description: "Display label. Defaults to the name."},
		{name: "description", kind: kindString, description: "Description."},
		{name: "is_deductible", kind: kindBool, mode: modeServerDefault, description: "Whether contributions of this type are tax deductible."},
		{name: "is_reserved", kind: kindBool, mode: modeServerDefault, description: "Whether the type is reserved by the system."},
		{name: "is_active", kind: kindBool, mode: modeServerDefault, description: "Whether the type is active."},
	},
})
