package provider

import (
	"context"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type monitorResource struct{ base }

func newMonitor() resource.Resource { return &monitorResource{base{name: "monitor"}} }

type monitorModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Kind              types.String `tfsdk:"kind"`
	URL               types.String `tfsdk:"url"`
	Hostname          types.String `tfsdk:"hostname"`
	Port              types.Int64  `tfsdk:"port"`
	DNSType           types.String `tfsdk:"dns_type"`
	DNSExpected       types.String `tfsdk:"dns_expected"`
	TLSMinDays        types.Int64  `tfsdk:"tls_min_days"`
	IntervalSeconds   types.Int64  `tfsdk:"interval_seconds"`
	TimeoutSeconds    types.Int64  `tfsdk:"timeout_seconds"`
	ExpectedStatus    types.Int64  `tfsdk:"expected_status"`
	GraceSeconds      types.Int64  `tfsdk:"grace_seconds"`
	Schedule          types.String `tfsdk:"schedule"`
	Timezone          types.String `tfsdk:"timezone"`
	OnDemand          types.Bool   `tfsdk:"on_demand"`
	PrivateLocationID types.String `tfsdk:"private_location_id"`
	ContentText       types.String `tfsdk:"content_text"`
	ContentMode       types.String `tfsdk:"content_mode"`
	RequestMethod     types.String `tfsdk:"request_method"`
	RequestHeaders    types.Map    `tfsdk:"request_headers"`
	RequestBody       types.String `tfsdk:"request_body"`
	Paused            types.Bool   `tfsdk:"paused"`
}

type header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type monitorJSON struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Kind              string  `json:"kind"`
	URL               *string `json:"url"`
	Hostname          *string `json:"hostname"`
	Port              *int64  `json:"port"`
	DNSType           *string `json:"dnsType"`
	DNSExpected       *string `json:"dnsExpected"`
	TLSMinDays        *int64  `json:"tlsMinDays"`
	IntervalSeconds   *int64  `json:"intervalSeconds"`
	TimeoutSeconds    *int64  `json:"timeoutSeconds"`
	ExpectedStatus    *int64  `json:"expectedStatus"`
	GraceSeconds      *int64  `json:"graceSeconds"`
	Schedule          *string `json:"schedule"`
	Timezone          *string `json:"timezone"`
	OnDemand          bool    `json:"onDemand"`
	PrivateLocationID *string `json:"privateLocationId"`
	Content           *struct {
		Text string `json:"text"`
		Mode string `json:"mode"`
	} `json:"content"`
	Request *struct {
		Method  string   `json:"method"`
		Headers []header `json:"headers"`
		Body    *string  `json:"body"`
	} `json:"request"`
	Paused bool `json:"paused"`
}

func (r *monitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	input := func(d string) schema.StringAttribute {
		return schema.StringAttribute{Optional: true, Description: d}
	}
	computedNumber := func(d string) schema.Int64Attribute {
		return schema.Int64Attribute{Optional: true, Computed: true, Description: d,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
	}
	resp.Schema = schema.Schema{
		Description: "A monitor. Destroying it archives it in Oxtle.",
		Attributes: map[string]schema.Attribute{
			"id":   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name": schema.StringAttribute{Required: true},
			"kind": schema.StringAttribute{Optional: true, Computed: true,
				Description:   "http (default), heartbeat, tcp, dns, tls, imap, pop3, udp or domain.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplaceIfConfigured()}},
			"url":                 input("Address for an http monitor."),
			"hostname":            input("Host for tcp, dns, tls, imap, pop3, udp and domain monitors."),
			"port":                computedNumber("Port for tcp, imap, pop3 and udp."),
			"dns_type":            schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"dns_expected":        input("Value the DNS answer must contain."),
			"tls_min_days":        computedNumber("Days of warning before a certificate or domain ends."),
			"interval_seconds":    computedNumber("Seconds between checks or expected heartbeats."),
			"timeout_seconds":     computedNumber("Seconds to wait for an answer."),
			"expected_status":     schema.Int64Attribute{Optional: true, Description: "HTTP status that counts as up. Any 2xx when unset."},
			"grace_seconds":       computedNumber("Heartbeat: how late it may be."),
			"schedule":            input("Heartbeat: cron schedule. Needs timezone."),
			"timezone":            input("Heartbeat: IANA time zone of the schedule."),
			"on_demand":           schema.BoolAttribute{Optional: true, Computed: true, Description: "Heartbeat: down only while a failure is reported."},
			"private_location_id": input("Check from this private location."),
			"content_text":        input("Text to look for in the page. Needs content_mode."),
			"content_mode":        input("contains or absent."),
			"request_method":      input("HTTP method. GET when unset."),
			"request_headers":     schema.MapAttribute{ElementType: types.StringType, Optional: true, Description: "Headers to send. They are stored in state: do not put secrets here."},
			"request_body":        input("Body to send."),
			"paused":              schema.BoolAttribute{Optional: true, Computed: true},
		},
	}
}

// ModifyPlan forgets values the server will work out again when a heartbeat changes shape.
func (r *monitorResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state, config monitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.OnDemand.IsNull() {
		plan.OnDemand = state.OnDemand
	}
	if config.Paused.IsNull() {
		plan.Paused = state.Paused
	}
	if !plan.Schedule.Equal(state.Schedule) || !plan.OnDemand.Equal(state.OnDemand) {
		if config.IntervalSeconds.IsNull() {
			plan.IntervalSeconds = types.Int64Unknown()
		}
		if config.GraceSeconds.IsNull() {
			plan.GraceSeconds = types.Int64Unknown()
		}
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

// The fields each kind accepts. The API refuses any other.
func monitorBody(ctx context.Context, m monitorModel) (map[string]any, error) {
	kind := "http"
	if known(m.Kind) {
		kind = m.Kind.ValueString()
	}
	var fields []string
	switch {
	case kind == "heartbeat" && m.OnDemand.ValueBool():
		fields = []string{"onDemand"}
	case kind == "heartbeat" && known(m.Schedule):
		fields = []string{"graceSeconds", "schedule", "timezone"}
	case kind == "heartbeat":
		fields = []string{"intervalSeconds", "graceSeconds", "timezone"}
	case kind == "http":
		fields = []string{"url", "intervalSeconds", "timeoutSeconds", "expectedStatus"}
	case kind == "dns":
		fields = []string{"hostname", "intervalSeconds", "timeoutSeconds", "dnsType", "dnsExpected"}
	case kind == "tls":
		fields = []string{"hostname", "intervalSeconds", "timeoutSeconds", "tlsMinDays"}
	case kind == "domain":
		fields = []string{"hostname", "tlsMinDays"}
	default:
		fields = []string{"hostname", "intervalSeconds", "timeoutSeconds", "port"}
	}
	body := map[string]any{"kind": kind, "name": m.Name.ValueString(), "privateLocationId": optional(m.PrivateLocationID)}
	add := func(field string, value interface {
		IsNull() bool
		IsUnknown() bool
	}, v func() any) {
		if slices.Contains(fields, field) && known(value) {
			body[field] = v()
		}
	}
	str := func(field string, v types.String) { add(field, v, func() any { return v.ValueString() }) }
	num := func(field string, v types.Int64) { add(field, v, func() any { return v.ValueInt64() }) }
	str("url", m.URL)
	str("hostname", m.Hostname)
	str("dnsType", m.DNSType)
	str("dnsExpected", m.DNSExpected)
	str("schedule", m.Schedule)
	str("timezone", m.Timezone)
	num("port", m.Port)
	num("tlsMinDays", m.TLSMinDays)
	num("intervalSeconds", m.IntervalSeconds)
	num("timeoutSeconds", m.TimeoutSeconds)
	num("expectedStatus", m.ExpectedStatus)
	num("graceSeconds", m.GraceSeconds)
	add("onDemand", m.OnDemand, func() any { return m.OnDemand.ValueBool() })
	if kind != "http" {
		return body, nil
	}
	body["content"] = nil
	if known(m.ContentText) {
		body["content"] = map[string]any{"text": m.ContentText.ValueString(), "mode": optional(m.ContentMode)}
	}
	body["request"] = nil
	if known(m.RequestMethod) || known(m.RequestHeaders) || known(m.RequestBody) {
		headers := []header{}
		if known(m.RequestHeaders) {
			values := map[string]string{}
			if diags := m.RequestHeaders.ElementsAs(ctx, &values, false); diags.HasError() {
				return nil, &apiError{Message: "request_headers must be text"}
			}
			for name, value := range values {
				headers = append(headers, header{name, value})
			}
			slices.SortFunc(headers, func(a, b header) int {
				if a.Name < b.Name {
					return -1
				}
				return 1
			})
		}
		method := "GET"
		if known(m.RequestMethod) {
			method = m.RequestMethod.ValueString()
		}
		body["request"] = map[string]any{"method": method, "headers": headers, "body": optional(m.RequestBody)}
	}
	return body, nil
}

func monitorState(ctx context.Context, prior monitorModel, j monitorJSON) monitorModel {
	m := prior
	m.ID, m.Kind = types.StringValue(j.ID), types.StringValue(j.Kind)
	m.Name = text(prior.Name, &j.Name, sameTrimmed)
	m.URL = text(prior.URL, j.URL, sameAddress)
	m.Hostname = text(prior.Hostname, j.Hostname, sameFold)
	m.DNSType = text(prior.DNSType, j.DNSType, sameTrimmed)
	m.DNSExpected = text(prior.DNSExpected, j.DNSExpected, sameFold)
	m.Schedule = text(prior.Schedule, j.Schedule, sameTrimmed)
	m.Timezone = text(prior.Timezone, j.Timezone, sameTrimmed)
	m.PrivateLocationID = text(prior.PrivateLocationID, j.PrivateLocationID, sameFold)
	m.Port, m.TLSMinDays = number(j.Port), number(j.TLSMinDays)
	m.IntervalSeconds, m.TimeoutSeconds = number(j.IntervalSeconds), number(j.TimeoutSeconds)
	m.ExpectedStatus, m.GraceSeconds = number(j.ExpectedStatus), number(j.GraceSeconds)
	m.OnDemand, m.Paused = types.BoolValue(j.OnDemand), types.BoolValue(j.Paused)
	m.ContentText, m.ContentMode = types.StringNull(), types.StringNull()
	if j.Content != nil {
		m.ContentText = text(prior.ContentText, &j.Content.Text, sameTrimmed)
		m.ContentMode = types.StringValue(j.Content.Mode)
	}
	if j.Request == nil {
		// A plain GET with nothing else is stored as no request at all.
		plain := !known(prior.RequestBody) || prior.RequestBody.ValueString() == ""
		if !(plain && (!known(prior.RequestMethod) || prior.RequestMethod.ValueString() == "GET") && len(prior.RequestHeaders.Elements()) == 0) {
			m.RequestMethod, m.RequestBody = types.StringNull(), types.StringNull()
			m.RequestHeaders = types.MapNull(types.StringType)
		}
		return m
	}
	if known(prior.RequestMethod) || j.Request.Method != "GET" {
		m.RequestMethod = types.StringValue(j.Request.Method)
	}
	m.RequestBody = text(prior.RequestBody, j.Request.Body, sameTrimmed)
	values := map[string]string{}
	for _, h := range j.Request.Headers {
		values[h.Name] = h.Value
	}
	before := map[string]string{}
	if known(prior.RequestHeaders) {
		prior.RequestHeaders.ElementsAs(ctx, &before, false)
	}
	same := len(before) == len(values)
	for name, value := range values {
		if old, ok := before[name]; !ok || !sameTrimmed(old, value) {
			same = false
		}
	}
	if !same {
		m.RequestHeaders = types.MapNull(types.StringType)
		if len(values) > 0 {
			m.RequestHeaders, _ = types.MapValueFrom(ctx, types.StringType, values)
		}
	}
	return m
}

// pause makes the monitor match the wanted paused value, then returns it.
func (r *monitorResource) pause(ctx context.Context, want types.Bool, j *monitorJSON) error {
	if !known(want) || want.ValueBool() == j.Paused {
		return nil
	}
	action := "/resume"
	if want.ValueBool() {
		action = "/pause"
	}
	var out struct{ Monitor monitorJSON }
	if err := r.api.post(ctx, "/monitors/"+j.ID+action, nil, &out); err != nil {
		return err
	}
	*j = out.Monitor
	return nil
}

func (r *monitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan monitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := monitorBody(ctx, plan)
	var out struct{ Monitor monitorJSON }
	if err == nil {
		err = r.api.post(ctx, "/monitors", body, &out)
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not create the monitor", err.Error())
		return
	}
	// Saved before pausing, so a failure there does not lose track of the monitor.
	err = r.pause(ctx, plan.Paused, &out.Monitor)
	state := monitorState(ctx, plan, out.Monitor)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if err != nil {
		resp.Diagnostics.AddError("Created, but could not pause the monitor", err.Error())
	}
}

func (r *monitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var prior monitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct{ Monitor monitorJSON }
	err := r.api.get(ctx, "/monitors/"+prior.ID.ValueString(), &out)
	if notFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read the monitor", err.Error())
		return
	}
	state := monitorState(ctx, prior, out.Monitor)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *monitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan monitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := monitorBody(ctx, plan)
	var current, out struct{ Monitor monitorJSON }
	if err == nil {
		err = r.api.get(ctx, "/monitors/"+plan.ID.ValueString(), &current)
	}
	if err == nil {
		// An edit resets the monitor's health, so pausing alone does not send one.
		if monitorUnchanged(ctx, plan, current.Monitor) {
			out = current
		} else {
			err = r.api.post(ctx, "/monitors/"+plan.ID.ValueString(), body, &out)
		}
	}
	if err == nil {
		err = r.pause(ctx, plan.Paused, &out.Monitor)
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not update the monitor", err.Error())
		return
	}
	state := monitorState(ctx, plan, out.Monitor)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func monitorUnchanged(ctx context.Context, plan monitorModel, j monitorJSON) bool {
	seen := monitorState(ctx, plan, j)
	a, errA := monitorBody(ctx, plan)
	b, errB := monitorBody(ctx, seen)
	return errA == nil && errB == nil && sameJSON(a, b)
}

func (r *monitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state monitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.api.post(ctx, "/monitors/"+state.ID.ValueString()+"/archive", nil, nil); err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Could not archive the monitor", err.Error())
	}
}
