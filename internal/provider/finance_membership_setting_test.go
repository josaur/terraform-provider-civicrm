package provider_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/josaur/terraform-provider-civicrm/internal/provider"
)

func TestAccFinancialType(t *testing.T) {
	const addr = "civicrm_financial_type.test"
	testEntityLifecycle(t, "FinancialType", "civicrm_financial_type", `
resource "civicrm_financial_type" "test" {
  name        = "tf_acc_financial_type"
  description = "created by a test"
}`, `
resource "civicrm_financial_type" "test" {
  name          = "tf_acc_financial_type"
  is_deductible = true
}`,
		resource.TestCheckResourceAttr(addr, "is_active", "true"),
		resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckNoResourceAttr(addr, "description"),
			resource.TestCheckResourceAttr(addr, "is_deductible", "true"),
		))
}

func TestAccGroupContact(t *testing.T) {
	const addr = "civicrm_group_contact.test"
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	testAccPreCheck(t)
	client := newTestClient(t)
	contact, err := client.Create("Contact", map[string]any{"contact_type": "Individual", "first_name": "TF", "last_name": "Member"})
	if err != nil {
		t.Fatal(err)
	}
	contactID, _ := provider.GetInt64(contact, "id")
	t.Cleanup(func() { _ = client.Delete("Contact", contactID) })

	config := func(extra string) string {
		return providerConfig() + fmt.Sprintf(`
resource "civicrm_group" "test" {
  name  = "tf_acc_group_contact"
  title = "TF Acc Group Contact"
}
resource "civicrm_group_contact" "test" {
  group_id   = civicrm_group.test.id
  contact_id = %d
  %s
}`, contactID, extra)
	}
	var membershipID int64
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "GroupContact", "civicrm_group_contact"),
		Steps: []resource.TestStep{
			{Config: config(""), Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "status", "Added"),
				func(s *terraform.State) error {
					_, err := fmt.Sscan(s.RootModule().Resources[addr].Primary.ID, &membershipID)
					return err
				},
			)},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			// A membership removed outside Terraform is restored.
			{
				PreConfig: func() {
					if _, err := client.Update("GroupContact", membershipID, map[string]any{"status": "Removed"}); err != nil {
						t.Fatal(err)
					}
				},
				Config: config(""),
				Check:  checkEntityAttr(t, "GroupContact", addr, "id", "status", "Added"),
			},
			{Config: config(`status = "Removed"`), Check: checkEntityAttr(t, "GroupContact", addr, "id", "status", "Removed")},
		},
	})
}

func TestAccSetting(t *testing.T) {
	const addr = "civicrm_setting.test"
	config := func(value string) string {
		return providerConfig() + `
resource "civicrm_setting" "test" {
  name  = "max_attachments"
  value = ` + value + `
}`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(`"{not json"`), ExpectError: regexp.MustCompile("Invalid JSON")},
			{Config: config("jsonencode(5)"), Check: resource.TestCheckResourceAttr(addr, "value", "5")},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			// A numeric string means the same as the number.
			{Config: config(`jsonencode("6")`), Check: resource.TestCheckResourceAttr(addr, "value", `"6"`)},
		},
	})
}

func TestAccSettingUnknownName(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: providerConfig() + `
resource "civicrm_setting" "test" {
  name  = "tf_acc_no_such_setting"
  value = jsonencode(1)
}`,
			ExpectError: regexp.MustCompile(`Unknown\s+settings`),
		}},
	})
}

func TestAccLookupDataSources(t *testing.T) {
	config := providerConfig() + `
resource "civicrm_custom_group" "test" {
  name    = "tf_acc_lookup_group"
  title   = "TF Acc Lookup Group"
  extends = "Individual"
}
resource "civicrm_custom_field" "test" {
  custom_group_id = civicrm_custom_group.test.id
  name            = "tf_acc_lookup_field"
  label           = "TF Acc Lookup Field"
  data_type       = "String"
  html_type       = "Text"
}
resource "civicrm_option_group" "test" {
  name  = "tf_acc_lookup_options"
  title = "TF Acc Lookup Options"
}
resource "civicrm_option_value" "test" {
  option_group_id = civicrm_option_group.test.id
  name            = "tf_acc_lookup_value"
  label           = "TF Acc Lookup Value"
  value           = "7"
}
resource "civicrm_tag" "test" {
  name     = "tf_acc_lookup_tag"
  used_for = ["civicrm_contact"]
}
resource "civicrm_financial_type" "test" {
  name = "tf_acc_lookup_financial_type"
}

data "civicrm_custom_group" "test" {
  name       = civicrm_custom_group.test.name
  depends_on = [civicrm_custom_group.test]
}
data "civicrm_custom_field" "test" {
  custom_group_name = civicrm_custom_group.test.name
  name              = civicrm_custom_field.test.name
  depends_on        = [civicrm_custom_field.test]
}
data "civicrm_option_value" "test" {
  option_group_name = civicrm_option_group.test.name
  name              = civicrm_option_value.test.name
  depends_on        = [civicrm_option_value.test]
}
data "civicrm_tag" "test" {
  name       = civicrm_tag.test.name
  depends_on = [civicrm_tag.test]
}
data "civicrm_financial_type" "test" {
  name       = civicrm_financial_type.test.name
  depends_on = [civicrm_financial_type.test]
}
`
	var checks []resource.TestCheckFunc
	for _, name := range []string{"custom_group", "custom_field", "option_value", "tag", "financial_type"} {
		checks = append(checks, resource.TestCheckResourceAttrPair(
			"data.civicrm_"+name+".test", "id", "civicrm_"+name+".test", "id"))
	}
	checks = append(checks,
		resource.TestCheckResourceAttr("data.civicrm_option_value.test", "value", "7"),
		resource.TestCheckResourceAttrSet("data.civicrm_custom_field.test", "column_name"))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config, Check: resource.ComposeAggregateTestCheckFunc(checks...)},
			{
				Config:      providerConfig() + "\n" + `data "civicrm_tag" "missing" { name = "tf_acc_no_such_tag" }`,
				ExpectError: regexp.MustCompile("found 0"),
			},
		},
	})
}
