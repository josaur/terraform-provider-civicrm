package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// This file implements resources that map one to one onto an APIv4 entity with
// an integer ID. Such a resource only has to declare its fields.

type fieldKind int

const (
	kindString fieldKind = iota
	kindInt
	kindBool
	kindJSON // a JSON object or array, held as a string in Terraform
	kindStringList
	kindIntList
)

type fieldMode int

const (
	// modeOptional fields are cleared in CiviCRM when removed from the config.
	modeOptional fieldMode = iota
	// modeRequired fields must be configured.
	modeRequired
	// modeServerDefault fields are filled by CiviCRM when not configured, and
	// are only sent when configured.
	modeServerDefault
)

type entityField struct {
	name     string // Terraform attribute name
	apiName  string // APIv4 field name, if different
	kind     fieldKind
	mode     fieldMode
	forceNew bool
	volatile bool // CiviCRM may change the value on its own, e.g. weights
	// defaultValue is used for a string field that is not configured.
	defaultValue string
	description  string
}

func (f entityField) api() string {
	if f.apiName != "" {
		return f.apiName
	}
	return f.name
}

type entitySpec struct {
	typeName    string // without the provider prefix
	entity      string // APIv4 entity
	description string
	fields      []entityField
	// failsAfterSaving names the fields that identify a new record, for
	// entities whose create and update actions save the record and then fail.
	// Such a failure is ignored if the record was saved as requested.
	failsAfterSaving []string
}

type entityResource struct {
	spec   entitySpec
	client *Client
}

var (
	_ resource.ResourceWithConfigure   = &entityResource{}
	_ resource.ResourceWithImportState = &entityResource{}
)

func newEntityResource(spec entitySpec) func() resource.Resource {
	return func() resource.Resource { return &entityResource{spec: spec} }
}

func (r *entityResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.spec.typeName
}

func (r *entityResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			Description:   "Unique ID.",
			Computed:      true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
		},
	}
	for _, f := range r.spec.fields {
		attributes[f.name] = f.attribute()
	}
	resp.Schema = schema.Schema{Description: r.spec.description, Attributes: attributes}
}

func (f entityField) attribute() schema.Attribute {
	required := f.mode == modeRequired
	computed := f.mode == modeServerDefault
	keep := computed && !f.volatile

	switch f.kind {
	case kindInt:
		a := schema.Int64Attribute{Description: f.description, Required: required, Optional: !required, Computed: computed}
		if keep {
			a.PlanModifiers = append(a.PlanModifiers, int64planmodifier.UseStateForUnknown())
		}
		if f.forceNew {
			a.PlanModifiers = append(a.PlanModifiers, int64planmodifier.RequiresReplaceIfConfigured())
		}
		return a
	case kindBool:
		a := schema.BoolAttribute{Description: f.description, Required: required, Optional: !required, Computed: computed}
		if keep {
			a.PlanModifiers = append(a.PlanModifiers, boolplanmodifier.UseStateForUnknown())
		}
		if f.forceNew {
			a.PlanModifiers = append(a.PlanModifiers, boolplanmodifier.RequiresReplaceIfConfigured())
		}
		return a
	case kindStringList, kindIntList:
		var element attr.Type = types.StringType
		if f.kind == kindIntList {
			element = types.Int64Type
		}
		a := schema.ListAttribute{Description: f.description, ElementType: element, Required: required, Optional: !required, Computed: computed}
		if keep {
			a.PlanModifiers = append(a.PlanModifiers, listplanmodifier.UseStateForUnknown())
		}
		if f.forceNew {
			a.PlanModifiers = append(a.PlanModifiers, listplanmodifier.RequiresReplaceIfConfigured())
		}
		return a
	default:
		a := schema.StringAttribute{Description: f.description, Required: required, Optional: !required, Computed: computed}
		if keep {
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.UseStateForUnknown())
		}
		if f.forceNew {
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.RequiresReplaceIfConfigured())
		}
		if f.kind == kindJSON {
			a.Validators = []validator.String{jsonDocumentValidator{}}
		}
		if f.defaultValue != "" {
			a.Computed = true
			a.Default = stringdefault.StaticString(f.defaultValue)
		}
		return a
	}
}

type jsonDocumentValidator struct{}

func (jsonDocumentValidator) Description(context.Context) string {
	return "must be a JSON object or array"
}

func (v jsonDocumentValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v jsonDocumentValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var document any
	err := json.Unmarshal([]byte(req.ConfigValue.ValueString()), &document)
	switch document.(type) {
	case map[string]any, []any:
		if err == nil {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Invalid JSON", "The value "+v.Description(ctx)+".")
}

func (r *entityResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

type attributeGetter interface {
	GetAttribute(context.Context, path.Path, any) diag.Diagnostics
}

type attributeSetter interface {
	attributeGetter
	SetAttribute(context.Context, path.Path, any) diag.Diagnostics
}

// values builds the API values from a plan. On update, removed optional fields
// are sent as null.
func (r *entityResource) values(ctx context.Context, plan attributeGetter, update bool) (map[string]any, diag.Diagnostics) {
	var diags diag.Diagnostics
	values := map[string]any{}
	for _, f := range r.spec.fields {
		p := path.Root(f.name)
		var value any
		var null, unknown bool

		switch f.kind {
		case kindInt:
			var v types.Int64
			diags.Append(plan.GetAttribute(ctx, p, &v)...)
			value, null, unknown = v.ValueInt64(), v.IsNull(), v.IsUnknown()
		case kindBool:
			var v types.Bool
			diags.Append(plan.GetAttribute(ctx, p, &v)...)
			value, null, unknown = v.ValueBool(), v.IsNull(), v.IsUnknown()
		case kindStringList, kindIntList:
			var v types.List
			diags.Append(plan.GetAttribute(ctx, p, &v)...)
			null, unknown = v.IsNull(), v.IsUnknown()
			if !null && !unknown {
				if f.kind == kindIntList {
					list := []int64{}
					diags.Append(v.ElementsAs(ctx, &list, false)...)
					value = list
				} else {
					list := []string{}
					diags.Append(v.ElementsAs(ctx, &list, false)...)
					value = list
				}
			}
		default:
			var v types.String
			diags.Append(plan.GetAttribute(ctx, p, &v)...)
			value, null, unknown = v.ValueString(), v.IsNull(), v.IsUnknown()
			if f.kind == kindJSON && !null && !unknown {
				var document any
				if err := json.Unmarshal([]byte(v.ValueString()), &document); err != nil {
					diags.AddAttributeError(p, "Invalid JSON", err.Error())
				}
				value = document
			}
		}

		switch {
		case unknown:
		case null:
			if update && f.mode == modeOptional {
				values[f.api()] = nil
			}
		default:
			values[f.api()] = value
		}
	}
	return values, diags
}

// store writes an API record into state, which must already hold the planned or
// prior values.
func (r *entityResource) store(ctx context.Context, record map[string]any, state attributeSetter) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, f := range r.spec.fields {
		p := path.Root(f.name)
		raw := record[f.api()]

		switch f.kind {
		case kindInt:
			v := types.Int64Null()
			if n, ok := GetInt64(record, f.api()); ok {
				v = types.Int64Value(n)
			}
			diags.Append(state.SetAttribute(ctx, p, v)...)
		case kindBool:
			v := types.BoolNull()
			if raw != nil {
				if b, ok := GetBool(record, f.api()); ok {
					v = types.BoolValue(b)
				}
			}
			diags.Append(state.SetAttribute(ctx, p, v)...)
		case kindStringList, kindIntList:
			var prior types.List
			diags.Append(state.GetAttribute(ctx, p, &prior)...)
			v, d := listState(ctx, f.kind, raw, prior)
			diags.Append(d...)
			diags.Append(state.SetAttribute(ctx, p, v)...)
		case kindJSON:
			var prior types.String
			diags.Append(state.GetAttribute(ctx, p, &prior)...)
			v, err := jsonState(raw, prior)
			if err != nil {
				diags.AddAttributeError(p, "Invalid value returned by CiviCRM", err.Error())
			}
			diags.Append(state.SetAttribute(ctx, p, v)...)
		default:
			var prior types.String
			diags.Append(state.GetAttribute(ctx, p, &prior)...)
			diags.Append(state.SetAttribute(ctx, p, stringState(record, f.api(), prior))...)
		}
	}
	return diags
}

// stringState treats null and "" as the same, and keeps whichever was
// configured.
func stringState(record map[string]any, key string, prior types.String) types.String {
	if s, ok := GetString(record, key); ok && s != "" {
		return types.StringValue(s)
	}
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == "" {
		return prior
	}
	return types.StringNull()
}

// jsonState keeps the prior string if it means the same as the API value, so
// that formatting and key order do not show up as drift.
func jsonState(raw any, prior types.String) (types.String, error) {
	known := !prior.IsNull() && !prior.IsUnknown()
	if known {
		var priorValue any
		if json.Unmarshal([]byte(prior.ValueString()), &priorValue) == nil {
			if reflect.DeepEqual(priorValue, raw) || (isEmptyDocument(priorValue) && isEmptyDocument(raw)) {
				return prior, nil
			}
		}
	}
	if raw == nil {
		return types.StringNull(), nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return types.StringNull(), err
	}
	return types.StringValue(string(encoded)), nil
}

// isEmptyDocument reports whether v is null, {} or []. PHP does not tell them
// apart.
func isEmptyDocument(v any) bool {
	switch d := v.(type) {
	case nil:
		return true
	case map[string]any:
		return len(d) == 0
	case []any:
		return len(d) == 0
	}
	return false
}

func listState(ctx context.Context, kind fieldKind, raw any, prior types.List) (types.List, diag.Diagnostics) {
	var element attr.Type = types.StringType
	if kind == kindIntList {
		element = types.Int64Type
	}
	items, _ := raw.([]any)
	if len(items) == 0 {
		if !prior.IsNull() && !prior.IsUnknown() && len(prior.Elements()) == 0 {
			return prior, nil
		}
		return types.ListNull(element), nil
	}
	if kind == kindIntList {
		list := make([]int64, 0, len(items))
		for i := range items {
			if n, ok := GetInt64(map[string]any{"v": items[i]}, "v"); ok {
				list = append(list, n)
			}
		}
		return types.ListValueFrom(ctx, element, list)
	}
	list := make([]string, 0, len(items))
	for i := range items {
		if s, ok := GetString(map[string]any{"v": items[i]}, "v"); ok {
			list = append(list, s)
		}
	}
	return types.ListValueFrom(ctx, element, list)
}

// refresh reads the record back after a write and stores it on top of the plan.
func (r *entityResource) refresh(ctx context.Context, id int64, plan tftypes.Value, state *tfsdk.State, diags *diag.Diagnostics) {
	record, err := r.fetch(id)
	if err != nil || record == nil {
		diags.AddError("Error reading "+r.spec.entity+" after writing",
			fmt.Sprintf("ID %d, found: %t, error: %v", id, record != nil, err))
		return
	}
	state.Raw = plan.Copy()
	diags.Append(state.SetAttribute(ctx, path.Root("id"), id)...)
	diags.Append(r.store(ctx, record, state)...)
}

// fetch returns the record with the given ID, or nil if there is none.
func (r *entityResource) fetch(id int64) (map[string]any, error) {
	records, err := r.client.Get(r.spec.entity, [][]any{{"id", "=", id}}, nil)
	if err != nil || len(records) == 0 {
		return nil, err
	}
	return records[0], nil
}

func (r *entityResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	values, diags := r.values(ctx, req.Plan, false)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := r.create(values)
	if err != nil {
		resp.Diagnostics.AddError("Error creating "+r.spec.entity, err.Error())
		return
	}
	r.refresh(ctx, id, req.Plan.Raw, &resp.State, &resp.Diagnostics)
}

func (r *entityResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var id types.Int64
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	record, err := r.fetch(id.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error reading "+r.spec.entity, err.Error())
		return
	}
	if record == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(r.store(ctx, record, &resp.State)...)
}

func (r *entityResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var id types.Int64
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	values, diags := r.values(ctx, req.Plan, true)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.update(id.ValueInt64(), values); err != nil {
		resp.Diagnostics.AddError("Error updating "+r.spec.entity, err.Error())
		return
	}
	r.refresh(ctx, id.ValueInt64(), req.Plan.Raw, &resp.State, &resp.Diagnostics)
}

func (r *entityResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var id types.Int64
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(r.spec.entity, id.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting "+r.spec.entity, err.Error())
	}
}

func (r *entityResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Could not parse import ID as integer: "+err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
