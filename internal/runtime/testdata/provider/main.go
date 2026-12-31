// The provider with the spec of the tests.
package main

import (
	"context"
	"log"
	"os"
	"time"

	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/metorial/terraform-provider-metorial/internal/provider"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

func main() {
	data, err := os.ReadFile(os.Getenv("TEST_SPEC"))
	if err != nil {
		log.Fatal(err)
	}
	custom, err := spec.Parse(data)
	if err != nil {
		log.Fatal(err)
	}

	factory := func() frameworkprovider.Provider { return provider.NewForTest(custom, 10*time.Millisecond) }
	err = providerserver.Serve(context.Background(), factory, providerserver.ServeOpts{
		Address: "registry.terraform.io/metorial/metorial", ProtocolVersion: 6,
	})
	if err != nil {
		log.Fatal(err)
	}
}
