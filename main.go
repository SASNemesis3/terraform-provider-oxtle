package main

import (
	"context"
	"log"

	"github.com/SASNemesis3/terraform-provider-oxtle/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev"

func main() {
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/SASNemesis3/oxtle",
	})
	if err != nil {
		log.Fatal(err)
	}
}
