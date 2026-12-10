package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.ResourceWithConfigure      = &settingResource{}
	_ resource.ResourceWithImportState    = &settingResource{}
	_ resource.ResourceWithValidateConfig = &settingResource{}
)

type settingResource struct {
	client *Client
}

type settingModel struct {
	ID    types.String `tfsdk:"id"`
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

func NewSettingResource() resource.Resource {
	return &settingResource{}
}

func (r *settingResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_setting"
}

func (r *settingResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages one CiviCRM setting of the current domain. Destroying the resource reverts the setting to its default, not to the value it had before.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Same as `name`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description:   "Name of the setting, as listed by the API `Setting.getFields`.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"value": schema.StringAttribute{
				Description: "Value as JSON, e.g. `jsonencode(\"INV_\")`, `jsonencode(5)` or `jsonencode([\"CiviEvent\"])`.",
				Required:    true,
			},
		},
	}
}

func (r *settingResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var value types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("value"), &value)...)
	if value.IsNull() || value.IsUnknown() {
		return
	}
	var decoded any
	if err := json.Unmarshal([]byte(value.ValueString()), &decoded); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("value"), "Invalid JSON",
			"The value must be JSON, use jsonencode(). "+err.Error())
	} else if decoded == nil {
		resp.Diagnostics.AddAttributeError(path.Root("value"), "Invalid value",
			"null is not supported. Remove the resource to revert the setting to its default.")
	}
}

func (r *settingResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *settingResource) call(action string, params map[string]any) (*APIResponse, error) {
	return r.client.doRequest(http.MethodPost, r.client.buildEndpoint("Setting", action), params)
}

// read returns the current value of a setting. CiviCRM answers with an error
// for names it does not know.
func (r *settingResource) read(name string) (any, error) {
	response, err := r.call("get", map[string]any{"select": []string{name}})
	if err != nil {
		return nil, err
	}
	if len(response.Values) == 0 {
		return nil, fmt.Errorf("CiviCRM returned no value for setting %q", name)
	}
	return response.Values[0]["value"], nil
}

func (r *settingResource) write(ctx context.Context, plan settingModel) (settingModel, error) {
	var value any
	if err := json.Unmarshal([]byte(plan.Value.ValueString()), &value); err != nil {
		return plan, err
	}
	name := plan.Name.ValueString()
	if _, err := r.call("set", map[string]any{"values": map[string]any{name: value}}); err != nil {
		return plan, err
	}
	stored, err := r.read(name)
	if err != nil {
		return plan, err
	}
	if !sameSetting(value, stored) {
		encoded, _ := json.Marshal(stored)
		return plan, fmt.Errorf("CiviCRM stored %s instead of the configured value", encoded)
	}
	plan.ID = plan.Name
	return plan, nil
}

func (r *settingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan settingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state, err := r.write(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Error writing setting", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *settingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan settingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state, err := r.write(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Error writing setting", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *settingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state settingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	stored, err := r.read(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading setting", err.Error())
		return
	}
	// Keep the configured spelling while it means the same as the stored value.
	var prior any
	if state.Value.IsNull() || json.Unmarshal([]byte(state.Value.ValueString()), &prior) != nil || !sameSetting(prior, stored) {
		encoded, err := json.Marshal(stored)
		if err != nil {
			resp.Diagnostics.AddError("Error reading setting", err.Error())
			return
		}
		state.Value = types.StringValue(string(encoded))
	}
	state.Name = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *settingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state settingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := r.call("revert", map[string]any{"select": []string{state.ID.ValueString()}})
	if err != nil {
		resp.Diagnostics.AddError("Error reverting setting", err.Error())
	}
}

func (r *settingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// sameSetting compares two decoded setting values. PHP does not keep booleans,
// numbers and numeric strings apart, so 1, "1" and true are the same.
func sameSetting(a, b any) bool {
	switch x := a.(type) {
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !sameSetting(x[i], y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k := range x {
			v, ok := y[k]
			if !ok || !sameSetting(x[k], v) {
				return false
			}
		}
		return true
	}
	s, okA := settingScalar(a)
	t, okB := settingScalar(b)
	if okA && okB {
		return s == t
	}
	return reflect.DeepEqual(a, b)
}

func settingScalar(v any) (string, bool) {
	switch s := v.(type) {
	case bool:
		if s {
			return "1", true
		}
		return "0", true
	case float64:
		return strconv.FormatFloat(s, 'f', -1, 64), true
	case string:
		return s, true
	}
	return "", false
}
