package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/dtsioumas/terraform-provider-protonpass/internal/passcli"
)

var _ datasource.DataSourceWithConfigure = (*vaultDataSource)(nil)

type vaultDataSource struct{ client *passcli.Client }

type vaultModel struct {
	Name    types.String `tfsdk:"name"`
	ShareID types.String `tfsdk:"share_id"`
	VaultID types.String `tfsdk:"vault_id"`
}

func newVaultDataSource() datasource.DataSource { return &vaultDataSource{} }

func (d *vaultDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vault"
}

func (d *vaultDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Looks up one vault by name. Fails when no vault or more than one vault has the name.",
		Attributes: map[string]schema.Attribute{
			"name":     schema.StringAttribute{Required: true, Description: "Vault name."},
			"share_id": schema.StringAttribute{Computed: true, Description: "Share ID used by item and grant resources."},
			"vault_id": schema.StringAttribute{Computed: true, Description: "Vault ID."},
		},
	}
}

func (d *vaultDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*passcli.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	d.client = client
}

func (d *vaultDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state vaultModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	vaults, err := d.client.ListVaults(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Listing vaults failed", err.Error())
		return
	}
	vault, err := passcli.FindVault(vaults, state.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Vault lookup failed", err.Error())
		return
	}
	state.ShareID = types.StringValue(vault.ShareID)
	state.VaultID = types.StringValue(vault.VaultID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
