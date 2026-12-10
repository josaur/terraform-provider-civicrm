package provider

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &EckEntityTypeResource{}
	_ resource.ResourceWithConfigure   = &EckEntityTypeResource{}
	_ resource.ResourceWithImportState = &EckEntityTypeResource{}
)

// EckEntityTypeResource manages entity types of the Entity Construction Kit
// extension (de.systopia.eck).
type EckEntityTypeResource struct {
	client *Client
}

type EckEntityTypeResourceModel struct {
	ID          types.Int64  `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Label       types.String `tfsdk:"label"`
	Icon        types.String `tfsdk:"icon"`
	HasSubtypes types.Bool   `tfsdk:"has_subtypes"`
	InRecent    types.Bool   `tfsdk:"in_recent"`
	APIName     types.String `tfsdk:"api_name"`
	TableName   types.String `tfsdk:"table_name"`
}

func NewEckEntityTypeResource() resource.Resource {
	return &EckEntityTypeResource{}
}

func (r *EckEntityTypeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_eck_entity_type"
}

func (r *EckEntityTypeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an entity type of the Entity Construction Kit (ECK) extension. " +
			"Deleting it also deletes its entities, subtypes and custom groups.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description:   "Unique ID of the entity type.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description:   "Machine name: letters, digits and underscores, at most 53 characters. Changing it replaces the type.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{eckNameValidator{}},
			},
			"label": schema.StringAttribute{
				Description: "Display label.",
				Required:    true,
			},
			"icon": schema.StringAttribute{
				Description: "Icon class, e.g. \"fa-star\".",
				Optional:    true,
			},
			"has_subtypes": schema.BoolAttribute{
				Description: "Whether the type has subtypes. Setting it to false deletes existing subtypes. Default: false.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"in_recent": schema.BoolAttribute{
				Description: "Whether entities show up in the recent items list. Default: true.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
			},
			"api_name": schema.StringAttribute{
				Description:   "API entity name (\"Eck_<name>\"). Use it as `extends` of a custom group.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"table_name": schema.StringAttribute{
				Description:   "Database table of the entity type.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// eckNameValidator rejects names that ECK would silently rewrite or truncate.
type eckNameValidator struct{}

var eckNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,53}$`)

func (eckNameValidator) Description(context.Context) string {
	return "must consist of 1 to 53 letters, digits or underscores"
}

func (v eckNameValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v eckNameValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if !eckNamePattern.MatchString(req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid ECK entity type name",
			fmt.Sprintf("%q %s.", req.ConfigValue.ValueString(), v.Description(ctx)))
	}
}

func (r *EckEntityTypeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func eckEntityTypeValues(m EckEntityTypeResourceModel) map[string]any {
	values := map[string]any{
		"label":        m.Label.ValueString(),
		"icon":         nil,
		"has_subtypes": m.HasSubtypes.ValueBool(),
		"in_recent":    m.InRecent.ValueBool(),
	}
	if !m.Icon.IsNull() {
		values["icon"] = m.Icon.ValueString()
	}
	return values
}

// read loads the entity type with the given ID into m. It returns false if the
// type does not exist.
func (r *EckEntityTypeResource) read(id int64, m *EckEntityTypeResourceModel) (bool, error) {
	results, err := r.client.Get("EckEntityType", [][]any{{"id", "=", id}},
		[]string{"*", "api_name", "table_name"})
	if err != nil || len(results) == 0 {
		return false, err
	}
	result := results[0]

	m.ID = types.Int64Value(id)
	m.Name = optionalString(result, "name")
	m.Label = optionalString(result, "label")
	m.Icon = optionalString(result, "icon")
	hasSubtypes, _ := GetBool(result, "has_subtypes")
	m.HasSubtypes = types.BoolValue(hasSubtypes)
	inRecent, _ := GetBool(result, "in_recent")
	m.InRecent = types.BoolValue(inRecent)
	m.APIName = optionalString(result, "api_name")
	m.TableName = optionalString(result, "table_name")
	return true, nil
}

func (r *EckEntityTypeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan EckEntityTypeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	values := eckEntityTypeValues(plan)
	values["name"] = plan.Name.ValueString()
	result, err := r.client.Create("EckEntityType", values)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ECK entity type", err.Error())
		return
	}
	id, ok := GetInt64(result, "id")
	if !ok {
		resp.Diagnostics.AddError("Error creating ECK entity type", "The API returned no ID.")
		return
	}

	// The create response is incomplete.
	found, err := r.read(id, &plan)
	if err != nil || !found {
		resp.Diagnostics.AddError("Error reading ECK entity type after create",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, found, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *EckEntityTypeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state EckEntityTypeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.read(state.ID.ValueInt64(), &state)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ECK entity type", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *EckEntityTypeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state EckEntityTypeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueInt64()
	if _, err := r.client.Update("EckEntityType", id, eckEntityTypeValues(plan)); err != nil {
		resp.Diagnostics.AddError("Error updating ECK entity type", err.Error())
		return
	}
	found, err := r.read(id, &plan)
	if err != nil || !found {
		resp.Diagnostics.AddError("Error reading ECK entity type after update",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, found, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *EckEntityTypeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state EckEntityTypeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete("EckEntityType", state.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting ECK entity type", err.Error())
	}
}

func (r *EckEntityTypeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Could not parse import ID as integer: "+err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
