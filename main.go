package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/metorial/terraform-provider-metorial/internal/provider"
)

var version = "dev"

func main() {
	debug := flag.Bool("debug", false, "wait for a debugger instead of being started by Terraform")
	flag.Parse()

	factory, err := provider.New(version)
	if err != nil {
		log.Fatal(err)
	}

	err = providerserver.Serve(context.Background(), factory, providerserver.ServeOpts{
		Address:         "registry.terraform.io/metorial/metorial",
		Debug:           *debug,
		ProtocolVersion: 6,
	})
	if err != nil {
		log.Fatal(err)
	}
}
