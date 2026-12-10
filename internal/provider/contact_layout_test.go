package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccContactLayout(t *testing.T) {
	requireExtension(t, "org.civicrm.contactlayout")

	const addr = "civicrm_contact_layout.test"
	testEntityLifecycle(t, "ContactLayout", "civicrm_contact_layout", `
resource "civicrm_contact_layout" "test" {
  label            = "tf_acc_layout"
  contact_type     = "Individual"
  contact_sub_type = ["Student"]
  blocks = jsonencode([
    [[{ name = "core.ContactInfo" }], [{ name = "core.Email" }]],
  ])
  tabs = jsonencode([{ id = "summary", is_active = true, title = "Overview" }])
}`, `
resource "civicrm_contact_layout" "test" {
  label  = "tf_acc_layout_renamed"
  blocks = jsonencode([
    [[{ name = "core.ContactInfo" }]],
    [[{ name = "core.Address" }]],
  ])
}`,
		resource.TestCheckResourceAttr(addr, "contact_sub_type.0", "Student"),
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckNoResourceAttr(addr, "contact_type"),
			resource.TestCheckNoResourceAttr(addr, "tabs"),
			checkEntityAttr(t, "ContactLayout", addr, "id", "label", "tf_acc_layout_renamed"),
		))
}
