package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func civiOfficeEditorConfig(name, active, extensions, typeConfig string) string {
	return providerConfig() + `
resource "civicrm_civioffice_document_editor" "test" {
  name            = "` + name + `"
  type            = "cool"
  is_active       = ` + active + `
  file_extensions = ` + extensions + `
  type_config     = ` + typeConfig + `
}

data "civicrm_civioffice_document_editor" "test" {
  id = civicrm_civioffice_document_editor.test.id
}
`
}

func TestAccCiviOfficeDocumentEditor(t *testing.T) {
	requireExtension(t, "de.systopia.civioffice")

	const addr = "civicrm_civioffice_document_editor.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "CiviofficeDocumentEditor", "civicrm_civioffice_document_editor"),
		Steps: []resource.TestStep{
			{
				// Inactive, so the editor does not interfere with the instance.
				Config: civiOfficeEditorConfig("tf_acc_editor", "false", `["odt", "docx"]`,
					`jsonencode({ cool_url = "https://cool.example.org", wopi_src_hostname = "" })`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "file_extensions.#", "2"),
					resource.TestCheckResourceAttr(addr, "file_extensions.0", "odt"),
					resource.TestCheckResourceAttr("data.civicrm_civioffice_document_editor.test", "name", "tf_acc_editor"),
				),
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			// Update everything, with an empty configuration object.
			{
				Config: civiOfficeEditorConfig("tf_acc_editor_renamed", "false", `["ods"]`, `"{}"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "type_config", "{}"),
					checkEntityAttr(t, "CiviofficeDocumentEditor", addr, "id", "name", "tf_acc_editor_renamed"),
				),
			},
		},
	})
}

func TestCiviOfficeDocumentEditorValidation(t *testing.T) {
	config := func(editorType, typeConfig string) string {
		return `
provider "civicrm" {
  url     = "http://localhost:1"
  api_key = "unused"
}

resource "civicrm_civioffice_document_editor" "bad" {
  name            = "bad"
  type            = "` + editorType + `"
  is_active       = false
  file_extensions = []
  type_config     = ` + typeConfig + `
}
`
	}
	resource.Test(t, resource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("word", `"{}"`), PlanOnly: true, ExpectError: regexp.MustCompile("Invalid document editor type")},
			{Config: config("cool", `"[1]"`), PlanOnly: true, ExpectError: regexp.MustCompile("Invalid JSON")},
		},
	})
}
