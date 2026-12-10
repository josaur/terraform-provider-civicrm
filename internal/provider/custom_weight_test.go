package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Without a configured weight CiviCRM assigns one. Creating a second group or
// field must neither fail nor leave a diff on the first (issue #14).
func TestAccCustomWeight_unset(t *testing.T) {
	config := func(titleSuffix string) string {
		return providerConfig() + `
resource "civicrm_custom_group" "a" {
  name    = "tf_acc_weight_a"
  title   = "TF Acc Weight A` + titleSuffix + `"
  extends = "Contribution"
}

resource "civicrm_custom_group" "b" {
  name       = "tf_acc_weight_b"
  title      = "TF Acc Weight B"
  extends    = "Contribution"
  depends_on = [civicrm_custom_group.a]
}

resource "civicrm_custom_field" "first" {
  custom_group_id = civicrm_custom_group.a.id
  name            = "tf_acc_weight_first"
  label           = "First` + titleSuffix + `"
  data_type       = "String"
  html_type       = "Text"
}

resource "civicrm_custom_field" "second" {
  custom_group_id = civicrm_custom_group.a.id
  name            = "tf_acc_weight_second"
  label           = "Second"
  data_type       = "String"
  html_type       = "Text"
  depends_on      = [civicrm_custom_field.first]
}`
	}
	emptyPlan := resource.ConfigPlanChecks{
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "CustomGroup", "civicrm_custom_group"),
		Steps: []resource.TestStep{
			{
				Config:           config(""),
				ConfigPlanChecks: emptyPlan,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("civicrm_custom_group.a", "weight"),
					resource.TestCheckResourceAttrSet("civicrm_custom_group.b", "weight"),
					resource.TestCheckResourceAttrSet("civicrm_custom_field.first", "weight"),
					resource.TestCheckResourceAttrSet("civicrm_custom_field.second", "weight"),
				),
			},
			// Updating something else must not move anything.
			{
				Config:           config(" updated"),
				ConfigPlanChecks: emptyPlan,
			},
		},
	})
}
