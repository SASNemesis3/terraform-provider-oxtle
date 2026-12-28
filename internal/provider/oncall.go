package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type scheduleResource struct{ base }

func newSchedule() resource.Resource { return &scheduleResource{base{name: "on_call_schedule"}} }

type scheduleModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	CompanyID     types.String `tfsdk:"company_id"`
	Enabled       types.Bool   `tfsdk:"enabled"`
	Timezone      types.String `tfsdk:"timezone"`
	StartsOn      types.String `tfsdk:"starts_on"`
	ShiftDays     types.Int64  `tfsdk:"shift_days"`
	HandoffMinute types.Int64  `tfsdk:"handoff_minute"`
	Members       []string     `tfsdk:"members"`
	WaitMinutes   types.Int64  `tfsdk:"wait_minutes"`
	Rounds        types.Int64  `tfsdk:"rounds"`
}

type scheduleJSON struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Company       *string  `json:"company"`
	Enabled       bool     `json:"enabled"`
	Timezone      string   `json:"timezone"`
	StartsOn      string   `json:"startsOn"`
	ShiftDays     int64    `json:"shiftDays"`
	HandoffMinute int64    `json:"handoffMinute"`
	Members       []string `json:"members"`
	WaitMinutes   int64    `json:"waitMinutes"`
	Rounds        int64    `json:"rounds"`
}

type onCallJSON struct {
	ScheduleID string         `json:"scheduleId"`
	Schedules  []scheduleJSON `json:"schedules"`
	People     []struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"people"`
}

func (r *scheduleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	number := func(value int64, d string) schema.Int64Attribute {
		return schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(value), Description: d}
	}
	resp.Schema = schema.Schema{
		Description: "An on-call rotation. Temporary covers are managed in Oxtle, not here.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":           schema.StringAttribute{Required: true},
			"company_id":     schema.StringAttribute{Optional: true, Description: "Only this company's incidents when set."},
			"enabled":        schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"timezone":       schema.StringAttribute{Required: true},
			"starts_on":      schema.StringAttribute{Required: true, Description: "First shift, as YYYY-MM-DD."},
			"shift_days":     number(7, "1 or 7."),
			"handoff_minute": number(540, "Minute of the day shifts change."),
			"members":        schema.ListAttribute{Required: true, ElementType: types.StringType, Description: "User ids in rotation order. See the oxtle_people data source."},
			"wait_minutes":   number(5, "Minutes before the next person is called."),
			"rounds":         number(2, "Times around the rotation."),
		},
	}
}

func scheduleBody(m scheduleModel) map[string]any {
	return map[string]any{"name": m.Name.ValueString(), "company": optional(m.CompanyID), "enabled": m.Enabled.ValueBool(),
		"timezone": m.Timezone.ValueString(), "startsOn": m.StartsOn.ValueString(), "shiftDays": m.ShiftDays.ValueInt64(),
		"handoffMinute": m.HandoffMinute.ValueInt64(), "members": m.Members, "waitMinutes": m.WaitMinutes.ValueInt64(), "rounds": m.Rounds.ValueInt64()}
}

func scheduleState(prior scheduleModel, j scheduleJSON) scheduleModel {
	members := j.Members
	if len(members) == len(prior.Members) {
		same := true
		for i := range members {
			same = same && strings.EqualFold(members[i], prior.Members[i])
		}
		if same {
			members = prior.Members
		}
	}
	return scheduleModel{ID: types.StringValue(j.ID), Name: text(prior.Name, &j.Name, sameTrimmed),
		CompanyID: text(prior.CompanyID, j.Company, sameFold), Enabled: types.BoolValue(j.Enabled),
		Timezone: types.StringValue(j.Timezone), StartsOn: types.StringValue(j.StartsOn), ShiftDays: types.Int64Value(j.ShiftDays),
		HandoffMinute: types.Int64Value(j.HandoffMinute), Members: members, WaitMinutes: types.Int64Value(j.WaitMinutes), Rounds: types.Int64Value(j.Rounds)}
}

func find(list []scheduleJSON, id string) (scheduleJSON, bool) {
	for _, s := range list {
		if s.ID == id {
			return s, true
		}
	}
	return scheduleJSON{}, false
}

func (r *scheduleResource) write(ctx context.Context, path string, plan scheduleModel) (scheduleModel, error) {
	var out onCallJSON
	if err := r.api.post(ctx, path, scheduleBody(plan), &out); err != nil {
		return plan, err
	}
	s, ok := find(out.Schedules, out.ScheduleID)
	if !ok {
		return plan, &apiError{Status: 500, Message: "the schedule was not in the answer"}
	}
	return scheduleState(plan, s), nil
}

func (r *scheduleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scheduleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state, err := r.write(ctx, "/on-call", plan)
	if err != nil {
		resp.Diagnostics.AddError("Could not create the schedule", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scheduleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var prior scheduleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out onCallJSON
	if err := r.api.get(ctx, "/on-call", &out); err != nil {
		resp.Diagnostics.AddError("Could not read on-call", err.Error())
		return
	}
	s, ok := find(out.Schedules, prior.ID.ValueString())
	if !ok {
		resp.State.RemoveResource(ctx)
		return
	}
	state := scheduleState(prior, s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scheduleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan scheduleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state, err := r.write(ctx, "/on-call/"+plan.ID.ValueString(), plan)
	if err != nil {
		resp.Diagnostics.AddError("Could not update the schedule", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scheduleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scheduleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.api.post(ctx, "/on-call/"+state.ID.ValueString()+"/delete", nil, nil); err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Could not delete the schedule", err.Error())
	}
}
