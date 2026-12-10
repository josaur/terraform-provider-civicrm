package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func dedupeConfig(title, weight string) string {
	return `
resource "civicrm_dedupe_rule_group" "test" {
  contact_type = "Individual"
  title        = "` + title + `"
  name         = "tf_acc_dedupe"
  threshold    = 10
  used         = "General"
}

resource "civicrm_dedupe_rule" "email" {
  dedupe_rule_group_id = civicrm_dedupe_rule_group.test.id
  rule_table           = "civicrm_email"
  rule_field           = "email"
  rule_weight          = ` + weight + `
}

resource "civicrm_dedupe_rule" "name" {
  dedupe_rule_group_id = civicrm_dedupe_rule_group.test.id
  rule_table           = "civicrm_contact"
  rule_field           = "last_name"
  rule_weight          = 5
  rule_length          = 4
}
`
}

func TestAccDedupeRule(t *testing.T) {
	testEntityLifecycle(t, "DedupeRuleGroup", "civicrm_dedupe_rule_group",
		dedupeConfig("TF Acc Dedupe", "10"),
		dedupeConfig("TF Acc Dedupe Renamed", "7"),
		resource.TestCheckResourceAttr("civicrm_dedupe_rule.name", "rule_length", "4"),
		resource.ComposeAggregateTestCheckFunc(
			checkEntityAttr(t, "DedupeRuleGroup", "civicrm_dedupe_rule_group.test", "id", "title", "TF Acc Dedupe Renamed"),
			checkEntityAttr(t, "DedupeRule", "civicrm_dedupe_rule.email", "id", "rule_weight", "7"),
		))
}
