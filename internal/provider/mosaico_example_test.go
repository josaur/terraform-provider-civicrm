package provider_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const mosaicoExampleDir = "../../examples/resources/civicrm_mosaico_template"

// The documented example is applied as it is, so the payload shown in the docs
// stays valid.
func TestAccMosaicoTemplate_documentedExample(t *testing.T) {
	requireExtension(t, "uk.co.vedaconsulting.mosaico")

	dir, err := filepath.Abs(mosaicoExampleDir)
	if err != nil {
		t.Fatal(err)
	}
	example, err := os.ReadFile(filepath.Join(dir, "resource.tf"))
	if err != nil {
		t.Fatal(err)
	}

	const addr = "civicrm_mosaico_template.default"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkDestroyByID(t, "MosaicoTemplate", "civicrm_mosaico_template"),
		Steps: []resource.TestStep{{
			Config: providerConfig() + "\n" + strings.ReplaceAll(string(example), "${path.module}", dir),
			Check: resource.ComposeAggregateTestCheckFunc(
				checkEntityAttr(t, "MosaicoTemplate", addr, "id", "base", "versafix-1"),
				resource.TestCheckResourceAttrSet(addr, "domain_id"),
			),
		}},
	})
}

func TestMosaicoExamplePayload(t *testing.T) {
	read := func(name string, target any) {
		data, err := os.ReadFile(filepath.Join(mosaicoExampleDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, target); err != nil {
			t.Fatalf("%s: %s", name, err)
		}
	}

	var metadata struct{ Template string }
	read("default.metadata.json", &metadata)
	// An absolute URL would tie the example to one server.
	if !strings.HasPrefix(metadata.Template, "ext/") {
		t.Errorf("metadata.template = %q, want a relative path", metadata.Template)
	}

	var content struct {
		MainBlocks struct {
			Blocks []struct{ Type string }
		}
	}
	read("default.content.json", &content)
	if len(content.MainBlocks.Blocks) == 0 {
		t.Error("content has no blocks")
	}
}
