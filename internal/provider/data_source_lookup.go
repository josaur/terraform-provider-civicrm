package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// This file implements data sources that find one record of an APIv4 entity by
// what a configuration knows about it, usually its machine name, so that
// configurations do not need numeric IDs.

type lookupKey struct {
	name        string    // Terraform attribute name
	apiName     string    // APIv4 filter
	kind        fieldKind // kindString or kindInt
	description string
}

type lookupSpec struct {
	typeName    string // without the provider prefix
	entity      string // APIv4 entity
	description string
	keys        []lookupKey
	fields      []entityField // exported attributes
}

type lookupDataSource struct {
	spec   lookupSpec
	client *Client
}

var _ datasource.DataSourceWithConfigure = &lookupDataSource{}

func newLookupDataSource(spec lookupSpec) func() datasource.DataSource {
	return func() datasource.DataSource { return &lookupDataSource{spec: spec} }
}

func (d *lookupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.spec.typeName
}

func (d *lookupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.Int64Attribute{Description: "Unique ID.", Computed: true},
	}
	for _, k := range d.spec.keys {
		if k.kind == kindInt {
			attributes[k.name] = schema.Int64Attribute{Description: k.description, Required: true}
		} else {
			attributes[k.name] = schema.StringAttribute{Description: k.description, Required: true}
		}
	}
	for _, f := range d.spec.fields {
		switch f.kind {
		case kindInt:
			attributes[f.name] = schema.Int64Attribute{Description: f.description, Computed: true}
		case kindBool:
			attributes[f.name] = schema.BoolAttribute{Description: f.description, Computed: true}
		default:
			attributes[f.name] = schema.StringAttribute{Description: f.description, Computed: true}
		}
	}
	resp.Schema = schema.Schema{Description: d.spec.description, Attributes: attributes}
}

func (d *lookupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *lookupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	where := [][]any{}
	criteria := []string{}
	for _, k := range d.spec.keys {
		if k.kind == kindInt {
			var v types.Int64
			resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(k.name), &v)...)
			where = append(where, []any{k.apiName, "=", v.ValueInt64()})
			criteria = append(criteria, fmt.Sprintf("%s %d", k.name, v.ValueInt64()))
			continue
		}
		var v types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(k.name), &v)...)
		where = append(where, []any{k.apiName, "=", v.ValueString()})
		criteria = append(criteria, fmt.Sprintf("%s %q", k.name, v.ValueString()))
	}
	if resp.Diagnostics.HasError() {
		return
	}
	records, err := d.client.Get(d.spec.entity, where, nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading "+d.spec.entity, err.Error())
		return
	}
	if len(records) != 1 {
		resp.Diagnostics.AddError(d.spec.entity+" not found",
			fmt.Sprintf("Expected one record with %s, found %d.", strings.Join(criteria, " and "), len(records)))
		return
	}
	id, ok := GetInt64(records[0], "id")
	if !ok {
		resp.Diagnostics.AddError("Error reading "+d.spec.entity, "The API returned no ID.")
		return
	}
	resp.State.Raw = req.Config.Raw.Copy()
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	exported := &entityResource{spec: entitySpec{fields: d.spec.fields}}
	resp.Diagnostics.Append(exported.store(ctx, records[0], &resp.State)...)
}
