package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &CiviOfficeDocumentEditorDataSource{}
	_ datasource.DataSourceWithConfigure = &CiviOfficeDocumentEditorDataSource{}
)

type CiviOfficeDocumentEditorDataSource struct {
	client *Client
}

func NewCiviOfficeDocumentEditorDataSource() datasource.DataSource {
	return &CiviOfficeDocumentEditorDataSource{}
}

func (d *CiviOfficeDocumentEditorDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_civioffice_document_editor"
}

func (d *CiviOfficeDocumentEditorDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a CiviOffice document editor by ID or name.",
		Attributes: map[string]schema.Attribute{
			"id":              schema.Int64Attribute{Description: "ID of the editor. Specify either id or name.", Optional: true, Computed: true},
			"name":            schema.StringAttribute{Description: "Name of the editor. Specify either id or name.", Optional: true, Computed: true},
			"type":            schema.StringAttribute{Description: "Editor type.", Computed: true},
			"is_active":       schema.BoolAttribute{Description: "Whether the editor is active.", Computed: true},
			"file_extensions": schema.ListAttribute{Description: "File extensions the editor handles.", Computed: true, ElementType: types.StringType},
			"type_config":     schema.StringAttribute{Description: "Type specific configuration as JSON.", Computed: true},
		},
	}
}

func (d *CiviOfficeDocumentEditorDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *Client, got: %T.", req.ProviderData))
		return
	}
	d.client = client
}

func (d *CiviOfficeDocumentEditorDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CiviOfficeDocumentEditorModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var where [][]any
	if !config.ID.IsNull() {
		where = append(where, []any{"id", "=", config.ID.ValueInt64()})
	}
	if !config.Name.IsNull() {
		where = append(where, []any{"name", "=", config.Name.ValueString()})
	}
	if len(where) == 0 {
		resp.Diagnostics.AddError("Missing Filter", "At least one of 'id' or 'name' must be specified.")
		return
	}

	results, err := d.client.Get(civiOfficeEditorEntity, where, nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading document editor", err.Error())
		return
	}
	// Editor names are not unique.
	if len(results) != 1 {
		resp.Diagnostics.AddError("Document editor not found or ambiguous",
			fmt.Sprintf("Expected exactly one document editor, found %d.", len(results)))
		return
	}
	if err := civiOfficeEditorState(ctx, results[0], &config); err != nil {
		resp.Diagnostics.AddError("Error reading document editor", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
}
