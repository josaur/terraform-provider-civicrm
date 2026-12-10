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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &EckSubtypeResource{}
	_ resource.ResourceWithConfigure   = &EckSubtypeResource{}
	_ resource.ResourceWithImportState = &EckSubtypeResource{}
)

// eckSubTypeGroup is the option group in which ECK stores all subtypes. The
// option value's `grouping` holds the name of the entity type.
const eckSubTypeGroup = "eck_sub_types"

// EckSubtypeResource manages subtypes of ECK entity types.
type EckSubtypeResource struct {
	client *Client
}

type EckSubtypeResourceModel struct {
	ID         types.Int64  `tfsdk:"id"`
	EntityType types.String `tfsdk:"entity_type"`
	Label      types.String `tfsdk:"label"`
	Value      types.String `tfsdk:"value"`
	Name       types.String `tfsdk:"name"`
}

func NewEckSubtypeResource() resource.Resource {
	return &EckSubtypeResource{}
}

func (r *EckSubtypeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_eck_subtype"
}

func (r *EckSubtypeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a subtype of an Entity Construction Kit (ECK) entity type.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description:   "Unique ID of the subtype.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"entity_type": schema.StringAttribute{
				Description:   "Name of the ECK entity type, which must have has_subtypes = true. Changing it replaces the subtype.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"label": schema.StringAttribute{
				Description: "Display label.",
				Required:    true,
			},
			"value": schema.StringAttribute{
				Description:   "Value assigned by CiviCRM. Use it in `extends_entity_column_value` of a custom group.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description:   "Machine name assigned by CiviCRM.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *EckSubtypeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// read loads the subtype with the given ID into m. It returns false if there is
// no ECK subtype with that ID.
func (r *EckSubtypeResource) read(id int64, m *EckSubtypeResourceModel) (bool, error) {
	results, err := r.client.Get("OptionValue", [][]any{
		{"id", "=", id},
		{"option_group_id:name", "=", eckSubTypeGroup},
	}, nil)
	if err != nil || len(results) == 0 {
		return false, err
	}
	result := results[0]

	m.ID = types.Int64Value(id)
	m.EntityType = optionalString(result, "grouping")
	m.Label = optionalString(result, "label")
	m.Value = optionalString(result, "value")
	m.Name = optionalString(result, "name")
	return true, nil
}

func (r *EckSubtypeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan EckSubtypeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API accepts subtypes for types that do not exist, so check first.
	entityType := plan.EntityType.ValueString()
	found, err := r.client.Get("EckEntityType",
		[][]any{{"name", "=", entityType}, {"has_subtypes", "=", true}}, []string{"id"})
	if err != nil {
		resp.Diagnostics.AddError("Error creating ECK subtype", err.Error())
		return
	}
	if len(found) == 0 {
		resp.Diagnostics.AddAttributeError(path.Root("entity_type"), "Entity type cannot have subtypes",
			fmt.Sprintf("There is no ECK entity type named %q with has_subtypes = true.", entityType))
		return
	}

	result, err := r.client.Create("OptionValue", map[string]any{
		"option_group_id.name": eckSubTypeGroup,
		"grouping":             entityType,
		"label":                plan.Label.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error creating ECK subtype", err.Error())
		return
	}
	id, ok := GetInt64(result, "id")
	if !ok {
		resp.Diagnostics.AddError("Error creating ECK subtype", "The API returned no ID.")
		return
	}

	exists, err := r.read(id, &plan)
	if err != nil || !exists {
		resp.Diagnostics.AddError("Error reading ECK subtype after create",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, exists, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *EckSubtypeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state EckSubtypeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.read(state.ID.ValueInt64(), &state)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ECK subtype", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *EckSubtypeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state EckSubtypeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueInt64()
	if _, err := r.client.Update("OptionValue", id, map[string]any{"label": plan.Label.ValueString()}); err != nil {
		resp.Diagnostics.AddError("Error updating ECK subtype", err.Error())
		return
	}
	found, err := r.read(id, &plan)
	if err != nil || !found {
		resp.Diagnostics.AddError("Error reading ECK subtype after update",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, found, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *EckSubtypeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state EckSubtypeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete("OptionValue", state.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting ECK subtype", err.Error())
	}
}

func (r *EckSubtypeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Could not parse import ID as integer: "+err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
