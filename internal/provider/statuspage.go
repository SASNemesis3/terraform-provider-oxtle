package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type statusPageResource struct{ base }

func newStatusPage() resource.Resource { return &statusPageResource{base{name: "status_page"}} }

type componentModel struct {
	MonitorID types.String `tfsdk:"monitor_id"`
	Label     types.String `tfsdk:"label"`
	Group     types.String `tfsdk:"group"`
}

type statusPageModel struct {
	ID         types.String     `tfsdk:"id"`
	Slug       types.String     `tfsdk:"slug"`
	Title      types.String     `tfsdk:"title"`
	Published  types.Bool       `tfsdk:"published"`
	Components []componentModel `tfsdk:"components"`
}

type statusPageJSON struct {
	ID         string `json:"id"`
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	Published  bool   `json:"published"`
	Components []struct {
		MonitorID string  `json:"monitorId"`
		Label     string  `json:"label"`
		Group     *string `json:"group"`
	} `json:"components"`
}

func (r *statusPageResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A status page. Destroying it unpublishes and deletes it.",
		Attributes: map[string]schema.Attribute{
			"id":        schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"slug":      schema.StringAttribute{Required: true, Description: "The page's address: /status/<slug>."},
			"title":     schema.StringAttribute{Required: true},
			"published": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"components": schema.ListNestedAttribute{Required: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
				"monitor_id": schema.StringAttribute{Required: true},
				"label":      schema.StringAttribute{Required: true, Description: "Public name."},
				"group":      schema.StringAttribute{Optional: true, Description: "Public group heading."},
			}}},
		},
	}
}

func statusPageBody(m statusPageModel) map[string]any {
	components := []map[string]any{}
	for _, c := range m.Components {
		item := map[string]any{"monitorId": c.MonitorID.ValueString(), "label": c.Label.ValueString()}
		if known(c.Group) {
			item["group"] = c.Group.ValueString()
		}
		components = append(components, item)
	}
	return map[string]any{"slug": m.Slug.ValueString(), "title": m.Title.ValueString(), "published": m.Published.ValueBool(), "components": components}
}

func statusPageState(prior statusPageModel, j statusPageJSON) statusPageModel {
	m := statusPageModel{ID: types.StringValue(j.ID), Published: types.BoolValue(j.Published), Components: []componentModel{}}
	m.Slug = text(prior.Slug, &j.Slug, sameFold)
	m.Title = text(prior.Title, &j.Title, sameTrimmed)
	for i, c := range j.Components {
		var old componentModel
		if i < len(prior.Components) {
			old = prior.Components[i]
		}
		m.Components = append(m.Components, componentModel{
			MonitorID: text(old.MonitorID, &c.MonitorID, sameFold),
			Label:     text(old.Label, &c.Label, sameTrimmed),
			Group:     text(old.Group, c.Group, sameTrimmed),
		})
	}
	return m
}

func (r *statusPageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan statusPageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct{ StatusPage statusPageJSON }
	if err := r.api.post(ctx, "/status-pages", statusPageBody(plan), &out); err != nil {
		resp.Diagnostics.AddError("Could not create the status page", err.Error())
		return
	}
	state := statusPageState(plan, out.StatusPage)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *statusPageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var prior statusPageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct{ StatusPage statusPageJSON }
	err := r.api.get(ctx, "/status-pages/"+prior.ID.ValueString(), &out)
	if notFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read the status page", err.Error())
		return
	}
	state := statusPageState(prior, out.StatusPage)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *statusPageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan statusPageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct{ StatusPage statusPageJSON }
	if err := r.api.post(ctx, "/status-pages/"+plan.ID.ValueString(), statusPageBody(plan), &out); err != nil {
		resp.Diagnostics.AddError("Could not update the status page", err.Error())
		return
	}
	state := statusPageState(plan, out.StatusPage)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *statusPageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state statusPageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	path := "/status-pages/" + state.ID.ValueString()
	err := r.api.post(ctx, path+"/unpublish", nil, nil)
	if err == nil {
		err = r.api.post(ctx, path+"/delete", nil, nil)
	}
	if err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Could not delete the status page", err.Error())
	}
}
