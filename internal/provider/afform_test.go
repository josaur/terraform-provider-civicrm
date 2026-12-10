package provider_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func afformConfig(title, field, extra string) string {
	return providerConfig() + `
resource "civicrm_afform" "test" {
  name  = "afformTfAcc"
  title = "` + title + `"
  layout = <<-EOT
    <af-form ctrl="afform">
      <af-entity data="{contact_type: 'Individual'}" type="Individual" name="Individual1" label="Individual 1" actions="{create: true, update: false}" security="RBAC" />
      <fieldset af-fieldset="Individual1" class="af-container">
        <af-field name="` + field + `" />
      </fieldset>
      <button class="af-button btn btn-primary" ng-click="afform.submit()">Submit</button>
    </af-form>
  EOT
` + extra + `
}
`
}

func checkAfformGone(t *testing.T) resource.TestCheckFunc {
	return func(*terraform.State) error {
		forms, err := newTestClient(t).Get("Afform", [][]any{{"name", "=", "afformTfAcc"}}, []string{"name"})
		if err != nil {
			return err
		}
		if len(forms) > 0 {
			return fmt.Errorf("form afformTfAcc still exists after destroy")
		}
		return nil
	}
}

func TestAccAfform(t *testing.T) {
	const addr = "civicrm_afform.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkAfformGone(t),
		Steps: []resource.TestStep{
			{
				Config: afformConfig("TF Acc Form", "first_name", `  server_route = "civicrm/tf-acc-form"
  permission   = ["access CiviCRM"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "id", "afformTfAcc"),
					resource.TestCheckResourceAttr(addr, "type", "form"),
					resource.TestMatchResourceAttr(addr, "layout", regexp.MustCompile("first_name")),
				),
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true},
			{
				Config: afformConfig("TF Acc Form Renamed", "last_name", `  description = "updated"
  permission  = ["access CiviCRM", "view all contacts"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(addr, "server_route"),
					resource.TestCheckResourceAttr(addr, "permission.#", "2"),
					resource.TestMatchResourceAttr(addr, "layout", regexp.MustCompile("last_name")),
				),
			},
		},
	})
}
