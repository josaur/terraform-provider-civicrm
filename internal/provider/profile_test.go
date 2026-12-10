package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func profileConfig(title, secondLabel string) string {
	return `
resource "civicrm_profile" "test" {
  title       = "` + title + `"
  name        = "tf_acc_profile"
  description = "created by a test"
}

resource "civicrm_profile_field" "test" {
  profile_id  = civicrm_profile.test.id
  field_name  = "first_name"
  field_type  = "Individual"
  label       = "First Name"
  is_required = true
  weight      = 1
}

resource "civicrm_profile_field" "email" {
  profile_id = civicrm_profile.test.id
  field_name = "email"
  field_type = "Contact"
  label      = "` + secondLabel + `"
  weight     = 2
  depends_on = [civicrm_profile_field.test]
}
`
}

func TestAccProfile(t *testing.T) {
	const addr = "civicrm_profile.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "UFGroup", "civicrm_profile"),
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + profileConfig("TF Acc Profile", "Email"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("civicrm_profile_field.test", "is_active", "true"),
					resource.TestCheckResourceAttr("civicrm_profile_field.email", "weight", "2"),
				),
			},
			// CiviCRM recalculates group_type after the fields were added.
			{ResourceName: addr, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"group_type"}},
			{ResourceName: "civicrm_profile_field.test", ImportState: true, ImportStateVerify: true},
			{
				Config: providerConfig() + profileConfig("TF Acc Profile Renamed", "Your Email"),
				Check: resource.ComposeAggregateTestCheckFunc(
					checkEntityAttr(t, "UFGroup", addr, "id", "title", "TF Acc Profile Renamed"),
					checkEntityAttr(t, "UFField", "civicrm_profile_field.email", "id", "label", "Your Email"),
				),
			},
		},
	})
}
