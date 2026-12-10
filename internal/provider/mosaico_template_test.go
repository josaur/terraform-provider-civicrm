package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func mosaicoTemplateConfig(title, greeting string) string {
	return providerConfig() + `
resource "civicrm_mosaico_template" "test" {
  title    = "` + title + `"
  base     = "versafix-1"
  html     = <<-EOT
    <!DOCTYPE html>
    <html><body><p>` + greeting + ` {contact.first_name} &amp; Grüße</p></body></html>
  EOT
  metadata = jsonencode({ template = "versafix-1" })
  content  = jsonencode({})
}
`
}

func TestAccMosaicoTemplate(t *testing.T) {
	requireExtension(t, "uk.co.vedaconsulting.mosaico")

	const addr = "civicrm_mosaico_template.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "MosaicoTemplate", "civicrm_mosaico_template"),
		Steps: []resource.TestStep{
			{
				Config: mosaicoTemplateConfig("TF Acc Mosaico", "Hello"),
				// Without a domain the template is invisible in the Mosaico UI.
				Check: resource.TestCheckResourceAttrSet(addr, "domain_id"),
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{
				Config: mosaicoTemplateConfig("TF Acc Mosaico Renamed", "Hi"),
				Check:  checkEntityAttr(t, "MosaicoTemplate", addr, "id", "title", "TF Acc Mosaico Renamed"),
			},
		},
	})
}
