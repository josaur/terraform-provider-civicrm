package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func eckConfig(typeAttrs, subtypeLabel string) string {
	return providerConfig() + `
resource "civicrm_eck_entity_type" "test" {
  name         = "TfAccType"
  has_subtypes = true
  ` + typeAttrs + `
}

resource "civicrm_eck_subtype" "test" {
  entity_type = civicrm_eck_entity_type.test.name
  label       = "` + subtypeLabel + `"
}

resource "civicrm_custom_group" "test" {
  name                        = "tf_acc_eck_group"
  title                       = "TF Acc ECK Group"
  extends                     = civicrm_eck_entity_type.test.api_name
  extends_entity_column_value = [civicrm_eck_subtype.test.value]
}
`
}

func TestAccEckEntityTypeAndSubtype(t *testing.T) {
	requireExtension(t, "de.systopia.eck")

	const (
		typeAddr    = "civicrm_eck_entity_type.test"
		subtypeAddr = "civicrm_eck_subtype.test"
	)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			checkDestroyByID(t, "EckEntityType", "civicrm_eck_entity_type"),
			checkDestroyByID(t, "OptionValue", "civicrm_eck_subtype"),
		),
		Steps: []resource.TestStep{
			{
				Config: eckConfig(`label = "TF Acc Type"
  icon  = "fa-star"`, "TF Acc Subtype"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typeAddr, "api_name", "Eck_TfAccType"),
					resource.TestCheckResourceAttrSet(typeAddr, "table_name"),
					resource.TestCheckResourceAttr(typeAddr, "in_recent", "true"),
					resource.TestCheckResourceAttrSet(subtypeAddr, "value"),
					resource.TestCheckResourceAttrSet(subtypeAddr, "name"),
					resource.TestCheckResourceAttr("civicrm_custom_group.test", "extends", "Eck_TfAccType"),
				),
			},
			{ResourceName: typeAddr, ImportState: true, ImportStateVerify: true},
			{ResourceName: subtypeAddr, ImportState: true, ImportStateVerify: true},
			// Update labels, unset the icon.
			{
				Config: eckConfig(`label     = "TF Acc Type Renamed"
  in_recent = false`, "TF Acc Subtype Renamed"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(typeAddr, "icon"),
					checkEntityAttr(t, "EckEntityType", typeAddr, "id", "label", "TF Acc Type Renamed"),
					checkEntityAttr(t, "OptionValue", subtypeAddr, "id", "label", "TF Acc Subtype Renamed"),
				),
			},
		},
	})
}

func TestAccEckSubtype_unknownType(t *testing.T) {
	requireExtension(t, "de.systopia.eck")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + `
resource "civicrm_eck_subtype" "orphan" {
  entity_type = "TfAccNoSuchType"
  label       = "Orphan"
}
`,
				ExpectError: regexp.MustCompile("Entity type cannot have subtypes"),
			},
		},
	})
}

func TestEckEntityTypeNameValidation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
provider "civicrm" {
  url     = "http://localhost:1"
  api_key = "unused"
}

resource "civicrm_eck_entity_type" "bad" {
  name  = "Not a valid name!"
  label = "Bad"
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("Invalid ECK entity type name"),
			},
		},
	})
}
