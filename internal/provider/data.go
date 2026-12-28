package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A data source that is one map from a readable name to an id.
type idsDataSource struct {
	name, description string
	read              func(ctx context.Context, c *client) (map[string]string, error)
	api               *client
}

func newPrivateLocations() datasource.DataSource {
	return &idsDataSource{name: "private_locations", description: "Private location ids by name.",
		read: func(ctx context.Context, c *client) (map[string]string, error) {
			var out struct {
				PrivateLocations []struct{ ID, Name string }
			}
			err := c.get(ctx, "/private-locations", &out)
			ids := map[string]string{}
			for _, l := range out.PrivateLocations {
				ids[l.Name] = l.ID
			}
			return ids, err
		}}
}

func newPeople() datasource.DataSource {
	return &idsDataSource{name: "people", description: "User ids by email address, for on-call schedules. Needs config:read.",
		read: func(ctx context.Context, c *client) (map[string]string, error) {
			var out onCallJSON
			err := c.get(ctx, "/on-call", &out)
			ids := map[string]string{}
			for _, p := range out.People {
				ids[p.Email] = p.ID
			}
			return ids, err
		}}
}

func (d *idsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.name
}

func (d *idsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: d.description, Attributes: map[string]schema.Attribute{
		"ids": schema.MapAttribute{Computed: true, ElementType: types.StringType},
	}}
}

func (d *idsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		d.api = c
	}
}

func (d *idsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	ids, err := d.read(ctx, d.api)
	if err != nil {
		resp.Diagnostics.AddError("Could not read "+d.name, err.Error())
		return
	}
	value, diags := types.MapValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state := struct {
		IDs types.Map `tfsdk:"ids"`
	}{value}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
