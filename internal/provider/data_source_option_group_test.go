package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccOptionGroupDataSource(t *testing.T) {
	const addr = "data.civicrm_option_group.gender"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + `
data "civicrm_option_group" "gender" {
  name = "gender"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(addr, "id"),
					resource.TestCheckResourceAttrSet(addr, "title"),
					resource.TestCheckResourceAttr(addr, "is_active", "true"),
				),
			},
			{
				Config: providerConfig() + `
data "civicrm_option_group" "missing" {
  name = "tf_acc_does_not_exist"
}
`,
				ExpectError: regexp.MustCompile("Option group not found"),
			},
		},
	})
}
