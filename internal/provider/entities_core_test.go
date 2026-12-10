package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// testEntityLifecycle creates a resource, imports it, updates it and checks that
// it is destroyed.
func testEntityLifecycle(t *testing.T, entity, resourceType, create, update string, createCheck, updateCheck resource.TestCheckFunc) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, entity, resourceType),
		Steps: []resource.TestStep{
			{Config: providerConfig() + create, Check: createCheck},
			{ResourceName: resourceType + ".test", ImportState: true, ImportStateVerify: true},
			{Config: providerConfig() + update, Check: updateCheck},
		},
	})
}

func TestAccLocationType(t *testing.T) {
	const addr = "civicrm_location_type.test"
	testEntityLifecycle(t, "LocationType", "civicrm_location_type", `
resource "civicrm_location_type" "test" {
  name         = "tf_acc_location"
  display_name = "TF Acc Location"
  vcard_name   = "TFACC"
  description  = "created by a test"
}`, `
resource "civicrm_location_type" "test" {
  name         = "tf_acc_location"
  display_name = "TF Acc Location Renamed"
  is_active    = false
}`,
		resource.TestCheckResourceAttr(addr, "is_active", "true"),
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckNoResourceAttr(addr, "description"),
			checkEntityAttr(t, "LocationType", addr, "id", "display_name", "TF Acc Location Renamed"),
		))
}

func TestAccWordReplacement(t *testing.T) {
	const addr = "civicrm_word_replacement.test"
	testEntityLifecycle(t, "WordReplacement", "civicrm_word_replacement", `
resource "civicrm_word_replacement" "test" {
  find_word    = "tf_acc_find"
  replace_word = "tf_acc_replace"
}`, `
resource "civicrm_word_replacement" "test" {
  find_word    = "tf_acc_find"
  replace_word = "tf_acc_replaced"
  match_type   = "exactMatch"
  is_active    = false
}`,
		resource.TestCheckResourceAttr(addr, "match_type", "wildcardMatch"),
		checkEntityAttr(t, "WordReplacement", addr, "id", "replace_word", "tf_acc_replaced"))
}

func TestAccJob(t *testing.T) {
	const addr = "civicrm_job.test"
	testEntityLifecycle(t, "Job", "civicrm_job", `
resource "civicrm_job" "test" {
  name       = "tf_acc_job"
  api_entity = "job"
  api_action = "geocode"
  parameters = "start=1\nend=10"
  is_active  = false
}`, `
resource "civicrm_job" "test" {
  name          = "tf_acc_job"
  api_entity    = "job"
  api_action    = "geocode"
  run_frequency = "Weekly"
  description   = "updated"
  is_active     = false
}`,
		resource.TestCheckResourceAttr(addr, "run_frequency", "Daily"),
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckNoResourceAttr(addr, "parameters"),
			checkEntityAttr(t, "Job", addr, "id", "run_frequency", "Weekly"),
		))
}
