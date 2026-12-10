package provider_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// checkCiviRulesParams inspects the stored params through the API, bypassing
// the provider's Read path. CiviRules must be able to unserialize() them once:
// a CiviCRM that serializes the field itself returns the decoded object, an
// older one returns the PHP array as a string. A value encoded twice shows up
// as a list holding a string and fails both.
func checkCiviRulesParams(t *testing.T, entity, resourceAddr, field string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceAddr]
		if !ok {
			return fmt.Errorf("resource %q not found in state", resourceAddr)
		}
		id, err := strconv.ParseInt(rs.Primary.Attributes["id"], 10, 64)
		if err != nil {
			return fmt.Errorf("resource %q has no valid id: %w", resourceAddr, err)
		}
		result, err := newTestClient(t).GetByID(entity, id, []string{field})
		if err != nil {
			return fmt.Errorf("GetByID(%s, %d): %w", entity, id, err)
		}
		switch v := result[field].(type) {
		case map[string]any:
			return nil
		case string:
			// "s:" would be a serialized string wrapping the real data.
			if strings.HasPrefix(v, "a:") && !strings.HasPrefix(v, "a:1:{i:0;s:") {
				return nil
			}
		}
		return fmt.Errorf("%s %d: %s is not stored as a PHP array encoded once: %#v", entity, id, field, result[field])
	}
}

// corruptCiviRulesParams overwrites the params of the record belonging to the
// named rule with a pre-serialized string, which a CiviCRM that serializes the
// field itself stores twice.
func corruptCiviRulesParams(t *testing.T, entity, ruleName, field string) {
	client := newTestClient(t)
	rules, err := client.Get("CiviRulesRule", [][]any{{"name", "=", ruleName}}, []string{"id"})
	if err != nil || len(rules) != 1 {
		t.Fatalf("lookup of rule %s: %v (%d results)", ruleName, err, len(rules))
	}
	records, err := client.Get(entity, [][]any{{"rule_id", "=", rules[0]["id"]}}, []string{"id"})
	if err != nil || len(records) != 1 {
		t.Fatalf("lookup of %s: %v (%d results)", entity, err, len(records))
	}
	id := int64(records[0]["id"].(float64))
	if _, err := client.Update(entity, id, map[string]any{field: `a:1:{s:5:"stale";i:1;}`}); err != nil {
		t.Fatalf("corrupting %s %d: %s", entity, id, err)
	}
}

func TestAccCiviRulesRuleResource_triggerParams(t *testing.T) {
	requireExtension(t, "org.civicoop.civirules")
	config := func(params string) string {
		return providerConfig() + `
resource "civicrm_civirules_trigger" "tp" {
  name       = "tf_acc_tp_trigger"
  label      = "TF Acceptance TriggerParams Trigger"
  class_name = "CRM_Civirules_Trigger_Cron"
  cron       = true
}

resource "civicrm_civirules_rule" "test" {
  name           = "tf_acc_tp_rule"
  label          = "TF Acceptance TriggerParams Rule"
  trigger_id     = civicrm_civirules_trigger.tp.id
  trigger_params = ` + params + `
}`
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "CiviRulesRule", "civicrm_civirules_rule"),
		Steps: []resource.TestStep{
			{
				Config: config(`jsonencode({ group_id = 4 })`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("civicrm_civirules_rule.test", "trigger_params", `{"group_id":4}`),
					checkEntityAttr(t, "CiviRulesRule", "civicrm_civirules_rule.test", "id", "trigger_params", `a:1:{s:8:"group_id";i:4;}`),
				),
			},
			{
				ResourceName:      "civicrm_civirules_rule.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// The previous, PHP-serialized format keeps working.
			{
				Config: config(`"a:1:{s:8:\"group_id\";i:5;}"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("civicrm_civirules_rule.test", "trigger_params", `a:1:{s:8:"group_id";i:5;}`),
					checkEntityAttr(t, "CiviRulesRule", "civicrm_civirules_rule.test", "id", "trigger_params", `a:1:{s:8:"group_id";i:5;}`),
				),
			},
		},
	})
}
