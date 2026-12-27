package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
)

func TestProviderMetadataAndSchemaValidate(t *testing.T) {
	p := New("test")()
	var meta fwprovider.MetadataResponse
	p.Metadata(context.Background(), fwprovider.MetadataRequest{}, &meta)
	if meta.TypeName != "protonpass" || meta.Version != "test" {
		t.Fatalf("metadata: %+v", meta)
	}
	var sch fwprovider.SchemaResponse
	p.Schema(context.Background(), fwprovider.SchemaRequest{}, &sch)
	if sch.Diagnostics.HasError() {
		t.Fatal(sch.Diagnostics)
	}
	if diags := sch.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatal(diags)
	}
}

func TestVaultDataSourceSchemaValidates(t *testing.T) {
	d := newVaultDataSource()
	var meta datasource.MetadataResponse
	d.Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: "protonpass"}, &meta)
	if meta.TypeName != "protonpass_vault" {
		t.Fatalf("type name %q", meta.TypeName)
	}
	var sch datasource.SchemaResponse
	d.Schema(context.Background(), datasource.SchemaRequest{}, &sch)
	if diags := sch.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatal(diags)
	}
}
