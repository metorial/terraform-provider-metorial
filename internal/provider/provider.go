// Package provider connects the spec with Terraform.
package provider

import (
	"context"
	"os"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metorial/terraform-provider-metorial/internal/client"
	"github.com/metorial/terraform-provider-metorial/internal/runtime"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

type metorialProvider struct {
	version string
	spec    *spec.Spec
	pause   *time.Duration
}

type settings struct {
	APIKey     types.String `tfsdk:"api_key"`
	APIHost    types.String `tfsdk:"api_host"`
	InstanceID types.String `tfsdk:"instance_id"`
}

// New makes the provider for the embedded spec.
func New(version string) (func() provider.Provider, error) {
	embedded, err := spec.Embedded()
	if err != nil {
		return nil, err
	}
	return func() provider.Provider {
		return &metorialProvider{version: version, spec: embedded}
	}, nil
}

// NewForTest takes another spec and another pause between reads.
func NewForTest(custom *spec.Spec, pause time.Duration) provider.Provider {
	return &metorialProvider{version: "test", spec: custom, pause: &pause}
}

func (p *metorialProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "metorial"
	resp.Version = p.version
}

func (p *metorialProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage providers, connectors, skills and portals of Metorial.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				MarkdownDescription: "Secret API key of the instance to manage. Defaults to the environment variable " +
					"`METORIAL_API_KEY`, which keeps it out of the config.",
			},
			"api_host": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "Address of the API, for on-premises installations. Defaults to the environment variable " +
					"`METORIAL_API_HOST`, then to the address in the key, then to `https://api.metorial.com`.",
			},
			"instance_id": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "ID of the instance to manage. Only needed for a key that reaches several instances. " +
					"Defaults to the environment variable `METORIAL_INSTANCE_ID`.",
			},
		},
	}
}

func (p *metorialProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config settings
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// While planning, a setting can come from a resource that doesn't exist yet. Without a client,
	// nothing is checked against the API during that plan.
	if config.APIKey.IsUnknown() || config.APIHost.IsUnknown() || config.InstanceID.IsUnknown() {
		return
	}

	key := valueOr(config.APIKey, "METORIAL_API_KEY")
	if key == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Missing API Key",
			"Set `api_key` or the environment variable METORIAL_API_KEY to a secret API key.")
		return
	}

	api, err := client.New(client.Config{
		APIKey:     key,
		APIHost:    valueOr(config.APIHost, "METORIAL_API_HOST"),
		InstanceID: valueOr(config.InstanceID, "METORIAL_INSTANCE_ID"),
		APIVersion: p.spec.APIVersion,
		UserAgent:  "terraform-provider-metorial/" + p.version,
	})
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("api_host"), "Invalid Provider Settings", err.Error())
		return
	}
	if p.pause != nil {
		api.ReadRetryDelay, api.PollInterval = *p.pause, *p.pause
	}

	shared := runtime.NewShared(api)
	resp.ResourceData = shared
	resp.DataSourceData = shared
}

func valueOr(value types.String, variable string) string {
	if text := value.ValueString(); text != "" {
		return text
	}
	return os.Getenv(variable)
}

func (p *metorialProvider) Resources(context.Context) []func() resource.Resource {
	result := []func() resource.Resource{}
	for _, name := range spec.SortedKeys(p.spec.Resources) {
		entry := p.spec.Resources[name]
		result = append(result, func() resource.Resource { return runtime.NewResource(name, entry) })
	}
	return result
}

func (p *metorialProvider) DataSources(context.Context) []func() datasource.DataSource {
	result := []func() datasource.DataSource{}
	for _, name := range spec.SortedKeys(p.spec.DataSources) {
		entry := p.spec.DataSources[name]
		result = append(result, func() datasource.DataSource { return runtime.NewDataSource(name, entry) })
	}
	return result
}
