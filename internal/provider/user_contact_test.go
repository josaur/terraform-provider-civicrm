package provider_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/josaur/terraform-provider-civicrm/internal/provider"
)

func TestAccUserContactDataSource(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	testAccPreCheck(t)
	// Every installation has at least the user of the administrator.
	matches, err := newTestClient(t).Get("UFMatch", [][]any{}, nil)
	if err != nil || len(matches) == 0 {
		t.Fatalf("no UFMatch record: %v", err)
	}
	ufID, _ := provider.GetInt64(matches[0], "uf_id")
	contactID, _ := provider.GetInt64(matches[0], "contact_id")

	config := func(id int64) string {
		return providerConfig() + fmt.Sprintf(`
data "civicrm_user_contact" "test" {
  uf_id = %d
}`, id)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(ufID), Check: resource.TestCheckResourceAttr("data.civicrm_user_contact.test", "contact_id", fmt.Sprint(contactID))},
			{Config: config(999999999), ExpectError: regexp.MustCompile("found 0")},
		},
	})
}
