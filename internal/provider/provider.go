// Package provider implements the Proton Pass provider.
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/dtsioumas/terraform-provider-protonpass/internal/passcli"
)

var _ provider.Provider = (*protonPassProvider)(nil)

type protonPassProvider struct{ version string }

type providerModel struct {
	CLIPath types.String `tfsdk:"cli_path"`
}

// New returns a provider factory for providerserver.Serve.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &protonPassProvider{version: version} }
}

func (p *protonPassProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "protonpass"
	resp.Version = p.version
}

func (p *protonPassProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages Proton Pass through the official pass-cli. Uses the existing pass-cli session, or logs in with PROTON_PASS_PERSONAL_ACCESS_TOKEN from the environment.",
		Attributes: map[string]schema.Attribute{
			"cli_path": schema.StringAttribute{
				Description: "Path to the pass-cli executable. Default: pass-cli from PATH.",
				Optional:    true,
			},
		},
	}
}

func (p *protonPassProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client := &passcli.Client{Path: cfg.CLIPath.ValueString()}
	if _, err := client.CheckVersion(ctx); err != nil {
		resp.Diagnostics.AddError("Unsupported pass-cli", err.Error())
		return
	}
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *protonPassProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newVaultDataSource}
}

func (p *protonPassProvider) Resources(_ context.Context) []func() resource.Resource {
	return nil
}
