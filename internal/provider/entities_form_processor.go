package provider

// Resources of the Form Processor extension (form-processor), which needs
// action-provider.

// NewFormProcessorResource manages form processors.
var NewFormProcessorResource = newEntityResource(entitySpec{
	typeName:    "form_processor",
	entity:      "FormProcessorInstance",
	description: "Manages a form processor (Form Processor extension). Add its inputs and actions with civicrm_form_processor_input and civicrm_form_processor_action.",
	fields: []entityField{
		{name: "title", mode: modeRequired, description: "Title."},
		{name: "name", mode: modeServerDefault, forceNew: true, description: "Machine name, used to call the form processor through the API. Default: derived from the title."},
		{name: "is_active", kind: kindBool, mode: modeRequired, description: "Whether the form processor is active."},
		{name: "description", description: "Description."},
		{name: "output_handler", mode: modeRequired, description: "How the response is built, e.g. \"OutputAllActionOutput\"."},
		{name: "output_handler_configuration", description: "Configuration of the output handler as a JSON string."},
		{name: "permission", description: "Permission required to call the form processor."},
		{name: "enable_default_data", kind: kindBool, mode: modeServerDefault, description: "Whether default data can be retrieved."},
	},
})

// NewFormProcessorInputResource manages the inputs of a form processor.
var NewFormProcessorInputResource = newEntityResource(entitySpec{
	typeName:    "form_processor_input",
	entity:      "FormProcessorInput",
	description: "Manages an input field of a form processor.",
	// Form Processor 3.3.5: create and update save the record, then fail.
	failsAfterSaving: []string{"form_processor_id", "name"},
	fields: []entityField{
		{name: "form_processor_id", kind: kindInt, mode: modeRequired, forceNew: true, description: "ID of the form processor."},
		{name: "name", mode: modeRequired, description: "Name of the parameter."},
		{name: "title", mode: modeRequired, description: "Title."},
		{name: "type", mode: modeRequired, description: "Input type, e.g. \"String\", \"Integer\" or \"Boolean\"."},
		{name: "is_required", kind: kindBool, mode: modeServerDefault, description: "Whether the parameter must be given."},
		{name: "default_value", description: "Value used when the parameter is not given."},
		{name: "weight", kind: kindInt, mode: modeServerDefault, volatile: true, description: "Sort order."},
		{name: "configuration", kind: kindJSON, mode: modeServerDefault, description: "Type specific configuration as JSON."},
	},
})

// NewFormProcessorActionResource manages the actions of a form processor.
var NewFormProcessorActionResource = newEntityResource(entitySpec{
	typeName:    "form_processor_action",
	entity:      "FormProcessorAction",
	description: "Manages an action that a form processor runs.",
	// Form Processor 3.3.5: create and update save the record, then fail.
	failsAfterSaving: []string{"form_processor_id", "name"},
	fields: []entityField{
		{name: "form_processor_id", kind: kindInt, mode: modeRequired, forceNew: true, description: "ID of the form processor."},
		{name: "name", mode: modeRequired, description: "Name of the action, used to refer to its output."},
		{name: "title", mode: modeRequired, description: "Title."},
		{name: "type", mode: modeRequired, description: "Action type of the Action Provider extension, e.g. \"SetValue\"."},
		{name: "configuration", kind: kindJSON, mode: modeServerDefault, description: "Action configuration as JSON."},
		{name: "mapping", kind: kindJSON, mode: modeServerDefault, description: "Mapping of parameters to inputs and earlier outputs, as JSON."},
		{name: "condition_configuration", kind: kindJSON, mode: modeServerDefault, description: "Condition under which the action runs, as JSON."},
		{name: "delay", description: "Delay before the action runs."},
		{name: "weight", kind: kindInt, mode: modeServerDefault, volatile: true, description: "Execution order."},
	},
})
