// Command terraform-provider-protonpass serves the Proton Pass provider.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/dtsioumas/terraform-provider-protonpass/internal/provider"
)

// version is set by the release build.
var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run with support for debuggers such as delve")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.opentofu.org/dtsioumas/protonpass",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
