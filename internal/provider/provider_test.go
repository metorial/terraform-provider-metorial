package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

// Terraform's own checks of the schemas: reserved names, types, combinations of flags.
func TestSchemasOfEmbeddedSpec(t *testing.T) {
	factory, err := New("test")
	if err != nil {
		t.Fatal(err)
	}
	server, err := providerserver.NewProtocol6WithError(factory())()
	if err != nil {
		t.Fatal(err)
	}

	response, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, diagnostic := range response.Diagnostics {
		t.Errorf("%s: %s", diagnostic.Summary, diagnostic.Detail)
	}
	if len(response.ResourceSchemas) == 0 || len(response.DataSourceSchemas) == 0 {
		t.Error("there are no resources or data sources")
	}
}

// The flow of a connector has to keep its types, so nothing in it may be dynamic.
func TestConnectorIsTyped(t *testing.T) {
	embedded, err := spec.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	var visit func(path string, current *spec.Type)
	visit = func(path string, current *spec.Type) {
		if current == nil {
			return
		}
		if current.IsUntyped() {
			t.Errorf("%s is dynamic", path)
		}
		visit(path+"[]", current.Element)
		for name, attribute := range current.Attributes {
			visit(path+"."+name, &attribute.Type)
		}
	}
	visit("connector", &spec.Type{Type: "object", Attributes: embedded.Resources["connector"].Attributes})
}
