// Package provider manages Oxtle monitoring configuration through the v1 API.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type oxtle struct{ version string }

// New returns the provider factory.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &oxtle{version} }
}

func (p *oxtle) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName, resp.Version = "oxtle", p.version
}

func (p *oxtle) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Monitors, status pages, maintenance windows and on-call schedules in Oxtle.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{Optional: true, Sensitive: true, Description: "API key. Defaults to OXTLE_API_KEY."},
			"url":     schema.StringAttribute{Optional: true, Description: "Defaults to OXTLE_URL, then https://oxtle.app."},
		},
	}
}

func (p *oxtle) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config struct {
		APIKey types.String `tfsdk:"api_key"`
		URL    types.String `tfsdk:"url"`
	}
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key, base := os.Getenv("OXTLE_API_KEY"), os.Getenv("OXTLE_URL")
	if known(config.APIKey) {
		key = config.APIKey.ValueString()
	}
	if known(config.URL) {
		base = config.URL.ValueString()
	}
	if base == "" {
		base = "https://oxtle.app"
	}
	if key == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Missing API key", "Set api_key or OXTLE_API_KEY.")
		return
	}
	c, err := newClient(base, key, p.version)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("url"), "Invalid url", err.Error())
		return
	}
	resp.ResourceData, resp.DataSourceData = c, c
}

func (p *oxtle) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{newMonitor, newStatusPage, newMaintenance, newSchedule}
}

func (p *oxtle) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newPrivateLocations, newPeople}
}

// base is what every resource shares: its name, the client and import by id.
type base struct {
	name string
	api  *client
}

func (b *base) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + b.name
}

func (b *base) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		b.api = c
	}
}

func (b *base) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
