package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &MosaicoTemplateResource{}
	_ resource.ResourceWithConfigure   = &MosaicoTemplateResource{}
	_ resource.ResourceWithImportState = &MosaicoTemplateResource{}
)

const mosaicoTemplateEntity = "MosaicoTemplate"

// MosaicoTemplateResource manages templates of the Mosaico extension
// (uk.co.vedaconsulting.mosaico).
type MosaicoTemplateResource struct {
	client *Client
}

type MosaicoTemplateModel struct {
	ID         types.Int64  `tfsdk:"id"`
	Title      types.String `tfsdk:"title"`
	Base       types.String `tfsdk:"base"`
	HTML       types.String `tfsdk:"html"`
	Metadata   types.String `tfsdk:"metadata"`
	Content    types.String `tfsdk:"content"`
	CategoryID types.Int64  `tfsdk:"category_id"`
	DomainID   types.Int64  `tfsdk:"domain_id"`
}

func NewMosaicoTemplateResource() resource.Resource {
	return &MosaicoTemplateResource{}
}

func (r *MosaicoTemplateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mosaico_template"
}

func (r *MosaicoTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a template of the Mosaico extension.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description:   "Unique ID of the template.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"title": schema.StringAttribute{
				Description: "Title of the template.",
				Required:    true,
			},
			"base": schema.StringAttribute{
				Description: "Name of an installed base template, e.g. \"versafix-1\".",
				Required:    true,
			},
			"html": schema.StringAttribute{
				Description: "Rendered HTML of the template. CiviCRM does not generate it from content.",
				Required:    true,
			},
			"metadata": schema.StringAttribute{
				Description: "Editor metadata as a JSON object.",
				Required:    true,
				Validators:  []validator.String{jsonObjectValidator{}},
			},
			"content": schema.StringAttribute{
				Description: "Editor content as a JSON object.",
				Required:    true,
				Validators:  []validator.String{jsonObjectValidator{}},
			},
			"category_id": schema.Int64Attribute{
				Description: "Value of the template category.",
				Optional:    true,
			},
			"domain_id": schema.Int64Attribute{
				Description:   "Domain of the template. Default: the current domain.",
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *MosaicoTemplateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *Client, got: %T.", req.ProviderData))
		return
	}
	r.client = client
}

func mosaicoTemplateValues(m MosaicoTemplateModel) map[string]any {
	values := map[string]any{
		"title":       m.Title.ValueString(),
		"base":        m.Base.ValueString(),
		"html":        m.HTML.ValueString(),
		"metadata":    m.Metadata.ValueString(),
		"content":     m.Content.ValueString(),
		"category_id": nil,
	}
	if !m.CategoryID.IsNull() {
		values["category_id"] = m.CategoryID.ValueInt64()
	}
	if !m.DomainID.IsNull() && !m.DomainID.IsUnknown() {
		values["domain_id"] = m.DomainID.ValueInt64()
	}
	return values
}

// currentDomainID returns the ID of the domain the API user works in.
func (r *MosaicoTemplateResource) currentDomainID() (int64, error) {
	domains, err := r.client.Get("Domain", [][]any{{"id", "=", "current_domain"}}, []string{"id"})
	if err != nil {
		return 0, err
	}
	if len(domains) == 0 {
		return 0, fmt.Errorf("current domain not found")
	}
	id, ok := GetInt64(domains[0], "id")
	if !ok {
		return 0, fmt.Errorf("current domain has no id")
	}
	return id, nil
}

// read loads the template with the given ID into m. It returns false if the
// template does not exist.
func (r *MosaicoTemplateResource) read(id int64, m *MosaicoTemplateModel) (bool, error) {
	results, err := r.client.Get(mosaicoTemplateEntity, [][]any{{"id", "=", id}}, nil)
	if err != nil || len(results) == 0 {
		return false, err
	}
	result := results[0]
	text := func(key string) types.String {
		s, _ := GetString(result, key)
		return types.StringValue(s)
	}
	number := func(key string) types.Int64 {
		if n, ok := GetInt64(result, key); ok {
			return types.Int64Value(n)
		}
		return types.Int64Null()
	}

	m.ID = types.Int64Value(id)
	m.Title = text("title")
	m.Base = text("base")
	m.HTML = text("html")
	m.Metadata = text("metadata")
	m.Content = text("content")
	m.CategoryID = number("category_id")
	m.DomainID = number("domain_id")
	return true, nil
}

func (r *MosaicoTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan MosaicoTemplateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	values := mosaicoTemplateValues(plan)
	// APIv4 leaves domain_id empty, which hides the template in the Mosaico UI.
	if _, ok := values["domain_id"]; !ok {
		domainID, err := r.currentDomainID()
		if err != nil {
			resp.Diagnostics.AddError("Error looking up the current domain", err.Error())
			return
		}
		values["domain_id"] = domainID
	}

	result, err := r.client.Create(mosaicoTemplateEntity, values)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Mosaico template", err.Error())
		return
	}
	id, ok := GetInt64(result, "id")
	if !ok {
		resp.Diagnostics.AddError("Error creating Mosaico template", "The API returned no ID.")
		return
	}
	found, err := r.read(id, &plan)
	if err != nil || !found {
		resp.Diagnostics.AddError("Error reading Mosaico template after create",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, found, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *MosaicoTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state MosaicoTemplateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.read(state.ID.ValueInt64(), &state)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Mosaico template", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *MosaicoTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state MosaicoTemplateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueInt64()
	if _, err := r.client.Update(mosaicoTemplateEntity, id, mosaicoTemplateValues(plan)); err != nil {
		resp.Diagnostics.AddError("Error updating Mosaico template", err.Error())
		return
	}
	found, err := r.read(id, &plan)
	if err != nil || !found {
		resp.Diagnostics.AddError("Error reading Mosaico template after update",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, found, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *MosaicoTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state MosaicoTemplateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(mosaicoTemplateEntity, state.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting Mosaico template", err.Error())
	}
}

func (r *MosaicoTemplateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Could not parse import ID as integer: "+err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
