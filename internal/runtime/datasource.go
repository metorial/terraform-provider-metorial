package runtime

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dataschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/metorial/terraform-provider-metorial/internal/client"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

var (
	_ datasource.DataSourceWithConfigure      = &genericDataSource{}
	_ datasource.DataSourceWithValidateConfig = &genericDataSource{}
)

type genericDataSource struct {
	name    string
	spec    *spec.DataSource
	client  *client.Client
	learned *learned
}

func NewDataSource(name string, entry *spec.DataSource) datasource.DataSource {
	return &genericDataSource{name: name, spec: entry}
}

func (d *genericDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.name
}

func (d *genericDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dataschema.Schema{
		MarkdownDescription: d.spec.Description,
		Attributes:          dataAttributes(d.spec.Attributes),
	}
}

func (d *genericDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if shared, ok := req.ProviderData.(*Shared); ok {
		d.client, d.learned = shared.client, &shared.learned
	}
}

func (d *genericDataSource) ValidateConfig(_ context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	config, err := fromTerraform(d.spec.Attributes, req.Config.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Unreadable Value", err.Error())
	}
	if config == nil {
		return
	}

	set, open := []string{}, false
	for _, name := range d.spec.By {
		if isUnknown(config[name]) {
			open = true
		} else if config[name] != nil {
			set = append(set, name)
		}
	}
	if len(set) > 1 || (len(set) == 0 && !open) {
		resp.Diagnostics.AddError("Invalid Combination",
			fmt.Sprintf("metorial_%s needs exactly one of %s.", d.name, quote(d.spec.By)))
	}
}

func (d *genericDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	config, err := fromTerraform(d.spec.Attributes, req.Config.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Unreadable Value", err.Error())
		return
	}
	if d.client == nil {
		resp.Diagnostics.AddError("Provider Not Configured",
			"The provider has no API key. Set `api_key` or the environment variable METORIAL_API_KEY.")
		return
	}

	op := &operation{
		builder:     builder{attributes: d.spec.Attributes, wanted: config},
		ctx:         ctx,
		client:      d.client,
		title:       fmt.Sprintf("Reading metorial_%s Failed", d.name),
		diagnostics: &resp.Diagnostics,
	}

	if !isSet(config["id"]) {
		id := d.find(op, config, &resp.Diagnostics)
		if id == "" {
			return
		}
		config["id"] = id
	}

	responses, err := fetch(op, &d.spec.Read, d.spec.Reads, nil)
	if isMissing(err) || (err == nil && isGone(d.spec.Gone, responses[""])) {
		resp.Diagnostics.AddError("Not Found", fmt.Sprintf("There is no metorial_%s with the ID %q.", d.name, config["id"]))
		return
	}
	if err != nil {
		op.report(err, nil)
		return
	}

	read := &reader{ctx: ctx, client: d.client, responses: responses, keep: map[string]bool{"id": true}}
	for _, name := range append(slices.Clone(d.spec.Parents), d.spec.By...) {
		if isSet(config[name]) {
			read.keep[name] = true
		}
	}
	result := read.all(d.spec.Attributes, config)
	if read.err != nil {
		op.report(read.err, nil)
		return
	}
	resp.State.Raw = toTerraform(d.spec.Attributes, result)
	// During apply, only data sources are read that couldn't be read during plan.
	d.learned.addAll(result)
}

// find looks for the one item with the wanted value.
func (d *genericDataSource) find(op *operation, config object, diagnostics *diag.Diagnostics) string {
	name := ""
	for _, candidate := range d.spec.By {
		if isSet(config[candidate]) {
			name = candidate
		}
	}
	if name == "" || d.spec.Find == nil {
		op.report(errors.New("there is nothing to look for"), nil)
		return ""
	}

	request, err := op.builder.request(&d.spec.Find.List, nil)
	if err != nil {
		op.report(err, nil)
		return ""
	}

	attribute := d.spec.Attributes[name]
	ids := []string{}
	read := &reader{ctx: op.ctx, client: op.client}
	err = op.client.List(op.ctx, request, func(item any) bool {
		value := read.attribute(name, attribute, nil, place{path: name, response: item, readable: true})
		if !isGone(d.spec.Gone, item) && equal(&attribute.Type, config[name], value) {
			id, _ := resolve(item, d.spec.Attributes["id"].Read.Path).(string)
			ids = append(ids, id)
		}
		return true
	})
	if err != nil {
		op.report(err, nil)
		return ""
	}

	switch len(ids) {
	case 1:
		return ids[0]
	case 0:
		diagnostics.AddAttributeError(diagnosticPath(d.spec.Attributes, name), "Not Found",
			fmt.Sprintf("There is no metorial_%s with the %s %s.", d.name, name, describe(config[name])))
	default:
		diagnostics.AddAttributeError(diagnosticPath(d.spec.Attributes, name), "Not Unique",
			fmt.Sprintf("There are %d with the %s %s. Use one of their IDs instead: %s.",
				len(ids), name, describe(config[name]), strings.Join(ids, ", ")))
	}
	return ""
}
