package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccCiviRulesRuleActionResource tests attaching an action to a rule.
// action_id 1 is assumed to exist in the test CiviCRM instance.
func TestAccCiviRulesRuleActionResource(t *testing.T) {
	requireExtension(t, "org.civicoop.civirules")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "CiviRulesRuleAction", "civicrm_civirules_rule_action"),
		Steps: []resource.TestStep{
			// Create: verify all set fields land in DB.
			{
				Config: providerConfig() + `
resource "civicrm_civirules_trigger" "action_test" {
  name       = "tf_acc_action_trigger"
  label      = "TF Acceptance Action Trigger"
  class_name = "CRM_Civirules_Trigger_Cron"
  cron       = true
}

resource "civicrm_civirules_rule" "action_test" {
  name       = "tf_acc_action_rule"
  label      = "TF Acceptance Action Rule"
  trigger_id = civicrm_civirules_trigger.action_test.id
  is_active  = true
}

resource "civicrm_civirules_rule_action" "test" {
  rule_id   = civicrm_civirules_rule.action_test.id
  action_id = 1
  is_active = true
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("civicrm_civirules_rule_action.test", "id"),
					resource.TestCheckResourceAttr("civicrm_civirules_rule_action.test", "is_active", "true"),
					checkEntityAttr(t, "CiviRulesRuleAction", "civicrm_civirules_rule_action.test", "id", "is_active", "true"),
				),
			},
			// Import
			{
				ResourceName:      "civicrm_civirules_rule_action.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update is_active: must be persisted in DB.
			{
				Config: providerConfig() + `
resource "civicrm_civirules_trigger" "action_test" {
  name       = "tf_acc_action_trigger"
  label      = "TF Acceptance Action Trigger"
  class_name = "CRM_Civirules_Trigger_Cron"
  cron       = true
}

resource "civicrm_civirules_rule" "action_test" {
  name       = "tf_acc_action_rule"
  label      = "TF Acceptance Action Rule"
  trigger_id = civicrm_civirules_trigger.action_test.id
  is_active  = true
}

resource "civicrm_civirules_rule_action" "test" {
  rule_id   = civicrm_civirules_rule.action_test.id
  action_id = 1
  is_active = false
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("civicrm_civirules_rule_action.test", "is_active", "false"),
					checkEntityAttr(t, "CiviRulesRuleAction", "civicrm_civirules_rule_action.test", "id", "is_active", "false"),
				),
			},
			// action_params as JSON: must be readable back as the same JSON,
			// and stored in CiviCRM as PHP serialize() data (not raw JSON) so
			// CiviRules' own unserialize() call can read it at runtime.
			{
				Config: providerConfig() + `
resource "civicrm_civirules_trigger" "action_test" {
  name       = "tf_acc_action_trigger"
  label      = "TF Acceptance Action Trigger"
  class_name = "CRM_Civirules_Trigger_Cron"
  cron       = true
}

resource "civicrm_civirules_rule" "action_test" {
  name       = "tf_acc_action_rule"
  label      = "TF Acceptance Action Rule"
  trigger_id = civicrm_civirules_trigger.action_test.id
  is_active  = true
}

resource "civicrm_civirules_rule_action" "test" {
  rule_id   = civicrm_civirules_rule.action_test.id
  action_id = 1
  is_active = true
  action_params = jsonencode({
    status_id = 2
    tag_ids   = [1, 2]
  })
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("civicrm_civirules_rule_action.test", "action_params", `{"status_id":2,"tag_ids":[1,2]}`),
					checkCiviRulesParams(t, "CiviRulesRuleAction", "civicrm_civirules_rule_action.test", "action_params"),
				),
			},
			// A record with unreadable params (here: a string where CiviCRM
			// expects the structure, or different content on older versions)
			// must be detected and rewritten by the next apply.
			{
				PreConfig: func() { corruptCiviRulesParams(t, "CiviRulesRuleAction", "tf_acc_action_rule", "action_params") },
				Config: providerConfig() + `
resource "civicrm_civirules_trigger" "action_test" {
  name       = "tf_acc_action_trigger"
  label      = "TF Acceptance Action Trigger"
  class_name = "CRM_Civirules_Trigger_Cron"
  cron       = true
}

resource "civicrm_civirules_rule" "action_test" {
  name       = "tf_acc_action_rule"
  label      = "TF Acceptance Action Rule"
  trigger_id = civicrm_civirules_trigger.action_test.id
  is_active  = true
}

resource "civicrm_civirules_rule_action" "test" {
  rule_id   = civicrm_civirules_rule.action_test.id
  action_id = 1
  is_active = true
  action_params = jsonencode({
    status_id = 2
    tag_ids   = [1, 2]
  })
}`,
				Check: checkCiviRulesParams(t, "CiviRulesRuleAction", "civicrm_civirules_rule_action.test", "action_params"),
			},
			// Import must survive the JSON <-> PHP serialize() round trip.
			{
				ResourceName:      "civicrm_civirules_rule_action.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
