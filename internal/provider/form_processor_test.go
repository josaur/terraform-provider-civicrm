package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func formProcessorConfig(title, inputTitle, inputExtra, value string) string {
	return `
resource "civicrm_form_processor" "test" {
  title          = "` + title + `"
  name           = "tf_acc_processor"
  is_active      = false
  output_handler = "OutputAllActionOutput"
}

resource "civicrm_form_processor_input" "email" {
  form_processor_id = civicrm_form_processor.test.id
  name              = "email"
  title             = "` + inputTitle + `"
  type              = "String"
  ` + inputExtra + `
}

resource "civicrm_form_processor_action" "set" {
  form_processor_id = civicrm_form_processor.test.id
  name              = "set_value"
  title             = "Set value"
  type              = "SetValue"
  configuration     = jsonencode({ value = "` + value + `" })
}
`
}

func TestAccFormProcessor(t *testing.T) {
	requireExtension(t, "form-processor")

	const (
		input  = "civicrm_form_processor_input.email"
		action = "civicrm_form_processor_action.set"
	)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "FormProcessorInstance", "civicrm_form_processor"),
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + formProcessorConfig("TF Acc Processor", "Email", `default_value = "a@example.org"`, "one"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(input, "default_value", "a@example.org"),
					resource.TestCheckResourceAttrSet(action, "weight"),
				),
			},
			{ResourceName: "civicrm_form_processor.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: input, ImportState: true, ImportStateVerify: true},
			{ResourceName: action, ImportState: true, ImportStateVerify: true},
			// Rename, remove the default value, change the action configuration.
			{
				Config: providerConfig() + formProcessorConfig("TF Acc Processor Renamed", "Your Email", `is_required = true`, "two"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(input, "default_value"),
					checkEntityAttr(t, "FormProcessorInstance", "civicrm_form_processor.test", "id", "name", "tf_acc_processor"),
					checkEntityAttr(t, "FormProcessorInput", input, "id", "title", "Your Email"),
					resource.TestCheckResourceAttr(action, "configuration", `{"value":"two"}`),
				),
			},
		},
	})
}
