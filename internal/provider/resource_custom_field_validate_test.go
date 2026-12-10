package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Invalid types must be rejected before anything reaches CiviCRM. The steps are
// plan-only so that a regression can never write a broken field to the
// instance. IsUnitTest runs them without TF_ACC; no CiviCRM is needed.
func TestCustomFieldResource_invalidTypes(t *testing.T) {
	config := func(dataType, htmlType string) string {
		return `
provider "civicrm" {
  url     = "http://civicrm.invalid"
  api_key = "unused"
}

resource "civicrm_custom_field" "test" {
  custom_group_id = 1
  name            = "tf_acc_invalid"
  label           = "Invalid"
  data_type       = "` + dataType + `"
  html_type       = "` + htmlType + `"
}`
	}

	resource.Test(t, resource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      config("Timestamp", "Select Date"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`"Timestamp" is not a valid value`),
			},
			{
				Config:      config("String", "Multi-Select"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`"Multi-Select" is not a valid value`),
			},
		},
	})
}
