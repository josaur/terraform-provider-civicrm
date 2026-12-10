package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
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
	_ resource.Resource                = &CiviOfficeDocumentEditorResource{}
	_ resource.ResourceWithConfigure   = &CiviOfficeDocumentEditorResource{}
	_ resource.ResourceWithImportState = &CiviOfficeDocumentEditorResource{}
)

const civiOfficeEditorEntity = "CiviofficeDocumentEditor"

// CiviOfficeDocumentEditorResource manages document editors of the CiviOffice
// extension (de.systopia.civioffice).
type CiviOfficeDocumentEditorResource struct {
	client *Client
}

type CiviOfficeDocumentEditorModel struct {
	ID             types.Int64  `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Type           types.String `tfsdk:"type"`
	IsActive       types.Bool   `tfsdk:"is_active"`
	FileExtensions types.List   `tfsdk:"file_extensions"`
	TypeConfig     types.String `tfsdk:"type_config"`
}

func NewCiviOfficeDocumentEditorResource() resource.Resource {
	return &CiviOfficeDocumentEditorResource{}
}

func (r *CiviOfficeDocumentEditorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_civioffice_document_editor"
}

func (r *CiviOfficeDocumentEditorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a document editor of the CiviOffice extension.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description:   "Unique ID of the editor.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description: "Name of the editor.",
				Required:    true,
			},
			"type": schema.StringAttribute{
				Description: "Editor type. Only \"cool\" (Collabora Online) is supported.",
				Required:    true,
				Validators:  []validator.String{civiOfficeEditorTypeValidator{}},
			},
			"is_active": schema.BoolAttribute{
				Description: "Whether the editor is active.",
				Required:    true,
			},
			"file_extensions": schema.ListAttribute{
				Description: "File extensions the editor handles, e.g. [\"docx\", \"odt\"].",
				Required:    true,
				ElementType: types.StringType,
			},
			"type_config": schema.StringAttribute{
				Description: "Type specific configuration as a JSON object. For \"cool\": cool_url and wopi_src_hostname.",
				Required:    true,
				Validators:  []validator.String{jsonObjectValidator{}},
			},
		},
	}
}

// civiOfficeEditorTypeValidator checks the editor type, because the API accepts
// any string.
type civiOfficeEditorTypeValidator struct{}

func (civiOfficeEditorTypeValidator) Description(context.Context) string {
	return `must be "cool"`
}

func (v civiOfficeEditorTypeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v civiOfficeEditorTypeValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.ConfigValue.ValueString() == "cool" {
		return
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Invalid document editor type",
		fmt.Sprintf("%q is not supported, type %s.", req.ConfigValue.ValueString(), v.Description(ctx)))
}

type jsonObjectValidator struct{}

func (jsonObjectValidator) Description(context.Context) string {
	return "must be a JSON object"
}

func (v jsonObjectValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v jsonObjectValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var object map[string]any
	if err := json.Unmarshal([]byte(req.ConfigValue.ValueString()), &object); err != nil || object == nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid JSON", "The value "+v.Description(ctx)+".")
	}
}

// civiOfficeTypeConfigState converts the type_config returned by the API to
// JSON. The prior string is kept if it means the same, so that formatting and
// key order do not show up as drift.
func civiOfficeTypeConfigState(raw any, prior types.String) (types.String, error) {
	// PHP returns an empty object as an empty list.
	if list, ok := raw.([]any); raw == nil || (ok && len(list) == 0) {
		raw = map[string]any{}
	}
	if !prior.IsNull() && !prior.IsUnknown() {
		var priorValue any
		if json.Unmarshal([]byte(prior.ValueString()), &priorValue) == nil && reflect.DeepEqual(priorValue, raw) {
			return prior, nil
		}
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return types.StringNull(), err
	}
	return types.StringValue(string(encoded)), nil
}

// civiOfficeEditorState copies an API record into m.
func civiOfficeEditorState(ctx context.Context, record map[string]any, m *CiviOfficeDocumentEditorModel) error {
	id, ok := GetInt64(record, "id")
	if !ok {
		return fmt.Errorf("record has no id")
	}
	m.ID = types.Int64Value(id)
	name, _ := GetString(record, "name")
	m.Name = types.StringValue(name)
	editorType, _ := GetString(record, "type")
	m.Type = types.StringValue(editorType)
	active, _ := GetBool(record, "is_active")
	m.IsActive = types.BoolValue(active)

	extensions := []string{}
	if raw, ok := record["file_extensions"].([]any); ok {
		for _, v := range raw {
			if s, ok := v.(string); ok {
				extensions = append(extensions, s)
			}
		}
	}
	list, diags := types.ListValueFrom(ctx, types.StringType, extensions)
	if diags.HasError() {
		return fmt.Errorf("invalid file_extensions: %v", diags)
	}
	m.FileExtensions = list

	config, err := civiOfficeTypeConfigState(record["type_config"], m.TypeConfig)
	if err != nil {
		return fmt.Errorf("invalid type_config: %w", err)
	}
	m.TypeConfig = config
	return nil
}

func civiOfficeEditorValues(ctx context.Context, m CiviOfficeDocumentEditorModel) (map[string]any, error) {
	extensions := []string{}
	if diags := m.FileExtensions.ElementsAs(ctx, &extensions, false); diags.HasError() {
		return nil, fmt.Errorf("invalid file_extensions: %v", diags)
	}
	var config map[string]any
	if err := json.Unmarshal([]byte(m.TypeConfig.ValueString()), &config); err != nil {
		return nil, fmt.Errorf("invalid type_config: %w", err)
	}
	return map[string]any{
		"name":            m.Name.ValueString(),
		"type":            m.Type.ValueString(),
		"is_active":       m.IsActive.ValueBool(),
		"file_extensions": extensions,
		"type_config":     config,
	}, nil
}

func (r *CiviOfficeDocumentEditorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// read loads the editor with the given ID into m. It returns false if the
// editor does not exist.
func (r *CiviOfficeDocumentEditorResource) read(ctx context.Context, id int64, m *CiviOfficeDocumentEditorModel) (bool, error) {
	results, err := r.client.Get(civiOfficeEditorEntity, [][]any{{"id", "=", id}}, nil)
	if err != nil || len(results) == 0 {
		return false, err
	}
	return true, civiOfficeEditorState(ctx, results[0], m)
}

func (r *CiviOfficeDocumentEditorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CiviOfficeDocumentEditorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	values, err := civiOfficeEditorValues(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Error creating document editor", err.Error())
		return
	}
	result, err := r.client.Create(civiOfficeEditorEntity, values)
	if err != nil {
		resp.Diagnostics.AddError("Error creating document editor", err.Error())
		return
	}
	id, ok := GetInt64(result, "id")
	if !ok {
		resp.Diagnostics.AddError("Error creating document editor", "The API returned no ID.")
		return
	}
	found, err := r.read(ctx, id, &plan)
	if err != nil || !found {
		resp.Diagnostics.AddError("Error reading document editor after create",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, found, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *CiviOfficeDocumentEditorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CiviOfficeDocumentEditorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.read(ctx, state.ID.ValueInt64(), &state)
	if err != nil {
		resp.Diagnostics.AddError("Error reading document editor", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *CiviOfficeDocumentEditorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state CiviOfficeDocumentEditorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueInt64()
	values, err := civiOfficeEditorValues(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Error updating document editor", err.Error())
		return
	}
	if _, err := r.client.Update(civiOfficeEditorEntity, id, values); err != nil {
		resp.Diagnostics.AddError("Error updating document editor", err.Error())
		return
	}
	found, err := r.read(ctx, id, &plan)
	if err != nil || !found {
		resp.Diagnostics.AddError("Error reading document editor after update",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, found, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *CiviOfficeDocumentEditorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CiviOfficeDocumentEditorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(civiOfficeEditorEntity, state.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting document editor", err.Error())
	}
}

func (r *CiviOfficeDocumentEditorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Could not parse import ID as integer: "+err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
