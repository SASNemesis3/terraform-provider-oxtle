package provider

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type maintenanceResource struct{ base }

func newMaintenance() resource.Resource {
	return &maintenanceResource{base{name: "maintenance_window"}}
}

type maintenanceModel struct {
	ID        types.String `tfsdk:"id"`
	Title     types.String `tfsdk:"title"`
	MonitorID types.String `tfsdk:"monitor_id"`
	CompanyID types.String `tfsdk:"company_id"`
	StartsAt  types.String `tfsdk:"starts_at"`
	EndsAt    types.String `tfsdk:"ends_at"`
	Revision  types.Int64  `tfsdk:"revision"`
}

type maintenanceJSON struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	MonitorID *string `json:"monitorId"`
	StartsAt  string  `json:"startsAt"`
	EndsAt    string  `json:"endsAt"`
	Revision  int64   `json:"revision"`
	Status    string  `json:"status"`
}

func (r *maintenanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A one-off maintenance window. It can be changed until it starts. Destroying it cancels it if it has not ended.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"title":      schema.StringAttribute{Required: true},
			"monitor_id": schema.StringAttribute{Optional: true, Description: "All of the company's monitors when unset."},
			"company_id": schema.StringAttribute{Optional: true, Description: "Your own company when unset.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"starts_at": schema.StringAttribute{Required: true, Description: "RFC 3339, for example 2027-03-01T22:00:00Z."},
			"ends_at":   schema.StringAttribute{Required: true, Description: "RFC 3339, at most 7 days after the start."},
			"revision":  schema.Int64Attribute{Computed: true},
		},
	}
}

func companyQuery(m maintenanceModel) string {
	if !known(m.CompanyID) {
		return ""
	}
	return "?companyId=" + url.QueryEscape(m.CompanyID.ValueString())
}

func maintenanceBody(m maintenanceModel) map[string]any {
	return map[string]any{"title": m.Title.ValueString(), "monitorId": optional(m.MonitorID),
		"startsAt": m.StartsAt.ValueString(), "endsAt": m.EndsAt.ValueString()}
}

func maintenanceState(prior maintenanceModel, j maintenanceJSON) maintenanceModel {
	return maintenanceModel{
		ID: types.StringValue(j.ID), CompanyID: prior.CompanyID, Revision: types.Int64Value(j.Revision),
		Title:     text(prior.Title, &j.Title, sameTrimmed),
		MonitorID: text(prior.MonitorID, j.MonitorID, sameFold),
		StartsAt:  text(prior.StartsAt, &j.StartsAt, sameInstant),
		EndsAt:    text(prior.EndsAt, &j.EndsAt, sameInstant),
	}
}

func (r *maintenanceResource) read(ctx context.Context, m maintenanceModel) (maintenanceJSON, error) {
	var out struct{ MaintenanceWindow maintenanceJSON }
	err := r.api.get(ctx, "/maintenance/"+m.ID.ValueString()+companyQuery(m), &out)
	return out.MaintenanceWindow, err
}

func (r *maintenanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan maintenanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct{ MaintenanceWindow maintenanceJSON }
	if err := r.api.post(ctx, "/maintenance"+companyQuery(plan), maintenanceBody(plan), &out); err != nil {
		resp.Diagnostics.AddError("Could not create the maintenance window", err.Error())
		return
	}
	state := maintenanceState(plan, out.MaintenanceWindow)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *maintenanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var prior maintenanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	j, err := r.read(ctx, prior)
	if notFound(err) {
		// Old windows drop off the list. One that is over is left alone, not made again.
		if ends, parse := time.Parse(time.RFC3339Nano, prior.EndsAt.ValueString()); parse == nil && ends.Before(time.Now()) {
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read the maintenance window", err.Error())
		return
	}
	if j.Status == "canceled" {
		resp.State.RemoveResource(ctx)
		return
	}
	state := maintenanceState(prior, j)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *maintenanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state maintenanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := maintenanceBody(plan)
	body["revision"] = state.Revision.ValueInt64()
	var out struct{ MaintenanceWindow maintenanceJSON }
	if err := r.api.post(ctx, "/maintenance/"+state.ID.ValueString()+companyQuery(plan), body, &out); err != nil {
		resp.Diagnostics.AddError("Could not change the maintenance window", err.Error())
		return
	}
	next := maintenanceState(plan, out.MaintenanceWindow)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *maintenanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state maintenanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	j, err := r.read(ctx, state)
	if err == nil && (j.Status == "scheduled" || j.Status == "active") {
		err = r.api.post(ctx, "/maintenance/"+j.ID+"/cancel"+companyQuery(state), map[string]any{"revision": j.Revision}, nil)
		var conflict *apiError
		// It may have ended between the two calls.
		if errors.As(err, &conflict) && conflict.Status == 409 {
			if now, again := r.read(ctx, state); again == nil && now.Status != "scheduled" && now.Status != "active" {
				err = nil
			}
		}
	}
	if err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Could not cancel the maintenance window", err.Error())
	}
}
