package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &OptionGroupDataSource{}
	_ datasource.DataSourceWithConfigure = &OptionGroupDataSource{}
)

// OptionGroupDataSource looks up an OptionGroup by name, mainly to add values
// to groups that are owned by CiviCRM core or an extension.
type OptionGroupDataSource struct {
	client *Client
}

func NewOptionGroupDataSource() datasource.DataSource {
	return &OptionGroupDataSource{}
}

func (d *OptionGroupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_option_group"
}

func (d *OptionGroupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a CiviCRM OptionGroup by name.",
		Attributes: map[string]schema.Attribute{
			"name":        schema.StringAttribute{Description: "Machine name of the option group.", Required: true},
			"id":          schema.Int64Attribute{Description: "Unique ID of the option group.", Computed: true},
			"title":       schema.StringAttribute{Description: "Display title.", Computed: true},
			"description": schema.StringAttribute{Description: "Description.", Computed: true},
			"data_type":   schema.StringAttribute{Description: "Data type of the values.", Computed: true},
			"is_active":   schema.BoolAttribute{Description: "Whether the option group is active.", Computed: true},
			"is_reserved": schema.BoolAttribute{Description: "Whether the option group is reserved.", Computed: true},
		},
	}
}

func (d *OptionGroupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *Client, got: %T.", req.ProviderData),
		)
		return
	}
	d.client = client
}

func (d *OptionGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config OptionGroupResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := config.Name.ValueString()
	results, err := d.client.Get("OptionGroup", [][]any{{"name", "=", name}}, nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading option group", err.Error())
		return
	}
	if len(results) == 0 {
		resp.Diagnostics.AddError("Option group not found", fmt.Sprintf("No option group named %q.", name))
		return
	}
	result := results[0]

	if id, ok := GetInt64(result, "id"); ok {
		config.ID = types.Int64Value(id)
	}
	config.Title = optionalString(result, "title")
	config.Description = optionalString(result, "description")
	config.DataType = optionalString(result, "data_type")
	if active, ok := GetBool(result, "is_active"); ok {
		config.IsActive = types.BoolValue(active)
	}
	if reserved, ok := GetBool(result, "is_reserved"); ok {
		config.IsReserved = types.BoolValue(reserved)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
}

// optionalString returns the string field, or null if it is unset or empty.
func optionalString(m map[string]any, key string) types.String {
	if s, ok := GetString(m, key); ok && s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}
