package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// afformResource manages FormBuilder forms. Unlike other entities, a form is
// identified by its name, has no delete action (revert removes it) and returns
// its layout only on request.
type afformResource struct {
	entityResource
}

var (
	_ resource.ResourceWithConfigure   = &afformResource{}
	_ resource.ResourceWithImportState = &afformResource{}
)

var afformSpec = entitySpec{
	typeName: "afform",
	entity:   "Afform",
	description: "Manages a FormBuilder form, search page or block (Afform in the API). " +
		"For a form shipped by an extension, destroying the resource restores the shipped version.",
	fields: []entityField{
		{name: "name", mode: modeRequired, forceNew: true, description: "Machine name, e.g. \"afformVolunteerSignup\"."},
		{name: "title", mode: modeRequired, description: "Title."},
		{name: "layout", mode: modeRequired, description: "Layout as FormBuilder HTML."},
		{name: "type", mode: modeServerDefault, description: "\"form\" (default), \"search\" or \"block\"."},
		{name: "description", description: "Description."},
		{name: "server_route", description: "Path under which the form is a page of its own, e.g. \"civicrm/volunteer-signup\"."},
		{name: "permission", kind: kindStringList, mode: modeServerDefault, description: "Permissions required to use the form."},
		{name: "is_public", kind: kindBool, mode: modeServerDefault, description: "Whether the page uses the public theme."},
		{name: "icon", description: "Icon class."},
		{name: "redirect", description: "Redirect URL after submission."},
		{name: "confirmation_message", description: "Message shown after submission."},
		{name: "submit_enabled", kind: kindBool, mode: modeServerDefault, description: "Whether submissions are accepted. Default: true."},
		{name: "create_submission", kind: kindBool, mode: modeServerDefault, description: "Whether submissions are logged."},
		{name: "placement", kind: kindStringList, description: "Places where the form is embedded, e.g. [\"dashboard_dashlet\"]."},
	},
}

// NewAfformResource manages FormBuilder forms.
func NewAfformResource() resource.Resource {
	return &afformResource{entityResource{spec: afformSpec}}
}

func (r *afformResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	r.entityResource.Schema(ctx, req, resp)
	resp.Schema.Attributes["id"] = schema.StringAttribute{
		Description:   "Same as name.",
		Computed:      true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

// call runs an Afform action with the layout as HTML.
func (r *afformResource) call(action string, params map[string]any) ([]map[string]any, error) {
	if action != "revert" {
		params["layoutFormat"] = "html"
	}
	resp, err := r.client.doRequest(http.MethodPost, r.client.buildEndpoint("Afform", action), params)
	if err != nil {
		return nil, err
	}
	return resp.Values, nil
}

// find returns the form with the given name, or nil if there is none.
func (r *afformResource) find(name string) (map[string]any, error) {
	forms, err := r.call("get", map[string]any{
		"where":  [][]any{{"name", "=", name}},
		"select": []string{"*", "layout"},
	})
	if err != nil || len(forms) == 0 {
		return nil, err
	}
	return forms[0], nil
}

func (r *afformResource) refresh(ctx context.Context, name string, plan tftypes.Value, state *tfsdk.State, diags *diag.Diagnostics) {
	form, err := r.find(name)
	if err != nil {
		diags.AddError("Error reading form after writing", err.Error())
		return
	}
	if form == nil {
		diags.AddError("Error reading form after writing", "Form "+name+" not found.")
		return
	}
	state.Raw = plan.Copy()
	diags.Append(state.SetAttribute(ctx, path.Root("id"), name)...)
	diags.Append(r.store(ctx, form, state)...)
}

func (r *afformResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	values, diags := r.values(ctx, req.Plan, false)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	name, _ := values["name"].(string)

	// create would silently overwrite a form of the same name.
	existing, err := r.find(name)
	if err != nil {
		resp.Diagnostics.AddError("Error creating form", err.Error())
		return
	}
	if existing != nil {
		resp.Diagnostics.AddError("Form already exists",
			"There is already a form named "+name+". Import it to manage it with Terraform.")
		return
	}
	if _, err := r.call("create", map[string]any{"values": values}); err != nil {
		resp.Diagnostics.AddError("Error creating form", err.Error())
		return
	}
	r.refresh(ctx, name, req.Plan.Raw, &resp.State, &resp.Diagnostics)
}

func (r *afformResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var name types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}
	form, err := r.find(name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading form", err.Error())
		return
	}
	if form == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(r.store(ctx, form, &resp.State)...)
}

func (r *afformResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var name types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &name)...)
	values, diags := r.values(ctx, req.Plan, true)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.call("update", map[string]any{
		"where":  [][]any{{"name", "=", name.ValueString()}},
		"values": values,
	}); err != nil {
		resp.Diagnostics.AddError("Error updating form", err.Error())
		return
	}
	r.refresh(ctx, name.ValueString(), req.Plan.Raw, &resp.State, &resp.Diagnostics)
}

func (r *afformResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var name types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.call("revert", map[string]any{"where": [][]any{{"name", "=", name.ValueString()}}}); err != nil {
		resp.Diagnostics.AddError("Error deleting form", err.Error())
	}
}

func (r *afformResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
