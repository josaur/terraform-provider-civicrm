package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func smartGroupConfig(title, savedSearchID string) string {
	attr := ""
	if savedSearchID != "" {
		attr = "saved_search_id = " + savedSearchID
	}
	return providerConfig() + `
resource "civicrm_saved_search" "smart" {
  name       = "tf_acc_smart_search"
  label      = "TF Acc Smart Search"
  api_entity = "Contact"
  api_params = jsonencode({
    version = 4
    select  = ["id"]
    where   = [["contact_type", "=", "Individual"]]
  })
}

resource "civicrm_group" "smart" {
  name  = "tf_acc_smart_group"
  title = "` + title + `"
  ` + attr + `
}

data "civicrm_group" "smart" {
  id = civicrm_group.smart.id
}
`
}

func TestAccGroupResource_smartGroup(t *testing.T) {
	const addr = "civicrm_group.smart"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "Group", "civicrm_group"),
		Steps: []resource.TestStep{
			{
				Config: smartGroupConfig("TF Acc Smart Group", "civicrm_saved_search.smart.id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(addr, "saved_search_id", "civicrm_saved_search.smart", "id"),
					resource.TestCheckResourceAttrPair("data.civicrm_group.smart", "saved_search_id", "civicrm_saved_search.smart", "id"),
				),
			},
			{
				ResourceName:      addr,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Leaving the attribute out must not unlink the saved search, so
			// that existing smart groups survive a provider upgrade.
			{
				Config: smartGroupConfig("TF Acc Smart Group Renamed", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(addr, "saved_search_id", "civicrm_saved_search.smart", "id"),
					checkEntityAttr(t, "Group", addr, "id", "title", "TF Acc Smart Group Renamed"),
				),
			},
		},
	})
}

func TestAccGroupResource_notSmart(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "Group", "civicrm_group"),
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + `
resource "civicrm_group" "plain" {
  name  = "tf_acc_plain_group"
  title = "TF Acc Plain Group"
}
`,
				Check: resource.TestCheckNoResourceAttr("civicrm_group.plain", "saved_search_id"),
			},
		},
	})
}
