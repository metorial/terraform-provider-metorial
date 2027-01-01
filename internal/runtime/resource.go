package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metorial/terraform-provider-metorial/internal/client"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

const (
	privateKey = "metorial"
	// After a write, a read may still see what was there before.
	settleAttempts = 4
)

var (
	_ resource.ResourceWithConfigure      = &genericResource{}
	_ resource.ResourceWithImportState    = &genericResource{}
	_ resource.ResourceWithModifyPlan     = &genericResource{}
	_ resource.ResourceWithValidateConfig = &genericResource{}
)

type genericResource struct {
	name   string
	spec   *spec.Resource
	client *client.Client
	// learned is shared by everything in this run of Terraform.
	learned *learned
}

func NewResource(name string, entry *spec.Resource) resource.Resource {
	return &genericResource{name: name, spec: entry}
}

// remembered is kept next to the state, where nobody sees it.
type remembered struct {
	// Imported: attributes that the API never returns are null because nobody knows them.
	Imported bool `json:"imported,omitempty"`
	// Unread: imported, but not read yet. Then parts are read although the state has none.
	Unread bool `json:"unread,omitempty"`
	// Unfinished has attributes that the API took, but whose work failed. The state keeps their old
	// values, so the next plan shows them again.
	Unfinished []string `json:"unfinished,omitempty"`
	// Parts has, for each part, a fingerprint of what the API returned right after it was set. The API
	// fills in defaults and shortens what is obvious. While it returns the same, nothing changed.
	Parts map[string]string `json:"parts,omitempty"`
	// Previewed goes from the plan to the apply: the parts that were checked, and whether the plan
	// warned that something is taken away.
	Previewed map[string]bool `json:"previewed,omitempty"`
	Files     *fileMemory     `json:"files,omitempty"`
}

type privateWriter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

type privateData interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

func recall(ctx context.Context, private privateData, diagnostics *diag.Diagnostics) remembered {
	data, problems := private.GetKey(ctx, privateKey)
	diagnostics.Append(problems...)
	result := remembered{}
	if len(data) > 0 {
		_ = json.Unmarshal(data, &result)
	}
	return result
}

func (m remembered) bytes() []byte {
	data, _ := json.Marshal(m)
	return data
}

func (r *genericResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.name
}

func (r *genericResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	text := r.spec.Description
	if r.spec.Notes != "" {
		text += "\n\n" + r.spec.Notes
	}
	resp.Schema = schema.Schema{MarkdownDescription: text, Attributes: resourceAttributes(r.spec.Attributes)}
}

func (r *genericResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if shared, ok := req.ProviderData.(*Shared); ok {
		r.client, r.learned = shared.client, &shared.learned
	}
}

func (r *genericResource) values(raw tftypes.Value, diagnostics *diag.Diagnostics) object {
	value, err := fromTerraform(r.spec.Attributes, raw)
	if err != nil {
		diagnostics.AddError("Unreadable Value", err.Error())
	}
	return value
}

func (r *genericResource) operation(ctx context.Context, verb string, wanted, prior object, diagnostics *diag.Diagnostics) *operation {
	if r.client == nil {
		diagnostics.AddError("Provider Not Configured",
			"The provider has no API key. Set `api_key` or the environment variable METORIAL_API_KEY.")
		return nil
	}
	return &operation{
		builder:     builder{attributes: r.spec.Attributes, wanted: wanted, prior: prior},
		ctx:         ctx,
		client:      r.client,
		title:       fmt.Sprintf("%s metorial_%s Failed", verb, r.name),
		diagnostics: diagnostics,
	}
}

func (r *genericResource) ValidateConfig(_ context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	config := r.values(req.Config.Raw, &resp.Diagnostics)
	if config == nil {
		return
	}
	check := validator{attributes: r.spec.Attributes, diagnostics: &resp.Diagnostics}
	check.resource(r.spec, config)
}

func (r *genericResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	config := r.values(req.Config.Raw, &resp.Diagnostics)
	state := r.values(req.State.Raw, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	plan := planner{
		attributes:   r.spec.Attributes,
		config:       config,
		state:        state,
		sameProvider: r.sameProvider(ctx, &resp.Diagnostics),
		hash:         r.hash(&resp.Diagnostics),
	}
	planned := plan.plan()
	if resp.Diagnostics.HasError() {
		return
	}

	whole := &spec.Type{Type: "object", Attributes: r.spec.Attributes}
	if state != nil {
		if equal(whole, planned, state) {
			resp.Plan.Raw = req.State.Raw
			return
		}

		preliminary := &operation{builder: builder{attributes: r.spec.Attributes, wanted: planned, prior: state}}
		plan.updating, plan.settled = true, map[string]bool{}
		for i := range r.spec.Parts {
			part := &r.spec.Parts[i]
			open := hasUnknown(planned[part.Attribute]) || slices.ContainsFunc(part.After, func(dotted string) bool {
				return hasUnknown(getPath(planned, dotted))
			})
			plan.settled[part.Source] = !open && !preliminary.partRuns(part)
		}
		planned = plan.plan()
	}
	resp.Plan.Raw = toTerraform(r.spec.Attributes, planned)

	replacing, memory := false, remembered{}
	if state != nil {
		memory = recall(ctx, req.Private, &resp.Diagnostics)
		for _, dotted := range replaced(r.spec, planned, state, r.unreadable(memory)) {
			resp.RequiresReplace.Append(diagnosticPath(r.spec.Attributes, dotted))
			replacing = true
		}
		if replacing && r.spec.ReplaceWarning != "" {
			resp.Diagnostics.AddWarning(fmt.Sprintf("metorial_%s Will Be Replaced", r.name), r.spec.ReplaceWarning)
		}
	}

	r.checkSetting(ctx, planned, state, replacing, &resp.Diagnostics)
	for i := range r.spec.Parts {
		r.planPart(ctx, &r.spec.Parts[i], config, planned, state, replacing, &memory, resp.Private, &resp.Diagnostics)
	}
	r.planFiles(ctx, planned, state, replacing, &memory, resp.Private, &resp.Diagnostics)
}

func (r *genericResource) sameProvider(ctx context.Context, diagnostics *diag.Diagnostics) func(a, b string) bool {
	return func(a, b string) bool {
		if r.client == nil {
			return false
		}
		first, err := r.client.ProviderID(ctx, a)
		if err != nil {
			if client.IsNotFound(err) {
				diagnostics.AddError("Unknown Provider", fmt.Sprintf(
					"There is no provider %q. Use the slug or the ID of a provider, like `github`. For a custom provider that is "+
						"`metorial_custom_provider.<name>.provider_id`.", a))
			} else {
				diagnostics.AddError("Provider Lookup Failed", err.Error())
			}
			return false
		}
		second, err := r.client.ProviderID(ctx, b)
		if err != nil && !client.IsNotFound(err) {
			diagnostics.AddError("Provider Lookup Failed", err.Error())
		}
		return err == nil && first == second
	}
}

func (r *genericResource) hash(diagnostics *diag.Diagnostics) func(string, any) any {
	return func(dotted string, folder any) any {
		if folder == nil || isUnknown(folder) {
			return folder
		}
		files, err := readSource(folder.(string))
		if err != nil {
			_, siblings := findAttribute(r.spec.Attributes, dotted)
			diagnostics.AddAttributeError(
				diagnosticPath(r.spec.Attributes, sibling(dotted, sourceDirOf(siblings))), "Unreadable Folder", err.Error())
			return nil
		}
		return hashSource(files)
	}
}

// unreadable has the attributes that are null after an import because the API never returns them.
func (r *genericResource) unreadable(memory remembered) map[string]bool {
	result := map[string]bool{}
	for _, rule := range r.spec.Unread {
		for _, dotted := range rule.Attributes {
			result[dotted] = true
		}
	}
	if !memory.Imported {
		return result
	}

	var visit func(all attributes, path string, readable bool)
	visit = func(all attributes, path string, readable bool) {
		for name, attribute := range all {
			dotted := joinPath(path, name)
			ownRead := !attribute.Read.Never && (readable || attribute.Read.Path != "")
			if !ownRead {
				result[dotted] = true
			}
			if attribute.Type.Type == "object" {
				visit(attribute.Attributes, dotted, ownRead)
			}
		}
	}
	visit(r.spec.Attributes, "", true)
	return result
}

func (r *genericResource) checkSetting(ctx context.Context, planned, state object, replacing bool, diagnostics *diag.Diagnostics) {
	setting := r.spec.Setting
	if setting == nil || r.client == nil {
		return
	}

	if state != nil && !replacing {
		versions := []string{}
		for _, name := range spec.SortedKeys(r.spec.Attributes) {
			if attribute := r.spec.Attributes[name]; attribute.WriteOnly != nil {
				versions = append(versions, attribute.WriteOnly.Version)
			}
		}
		raised := slices.ContainsFunc(versions, func(dotted string) bool {
			return !equal(nil, getPath(planned, dotted), getPath(state, dotted))
		})
		if len(versions) > 0 && !raised {
			return
		}
	}

	instance, err := r.client.Instance(ctx)
	if err != nil {
		diagnostics.AddWarning(setting.Title, "The settings of the project can't be read, so this wasn't checked: "+err.Error())
		return
	}
	if resolve(instance, setting.Path) == false {
		diagnostics.AddWarning(setting.Title, setting.Message)
	}
}

func (r *genericResource) planPart(
	ctx context.Context, part *spec.Part, config, planned, state object, replacing bool, memory *remembered,
	private privateWriter, diagnostics *diag.Diagnostics,
) {
	if state != nil && state[part.Attribute] != nil && config[part.Attribute] == nil && !replacing {
		diagnostics.AddAttributeWarning(diagnosticPath(r.spec.Attributes, part.Attribute),
			fmt.Sprintf("`%s` Is No Longer Managed", part.Attribute),
			fmt.Sprintf("`%s` was removed from the config. Terraform stops managing it, but it stays as it is.", part.Attribute))
		return
	}

	if r.client == nil || state == nil || replacing || !isSet(config[part.Attribute]) {
		return
	}
	op := r.operation(ctx, "Planning", withSecrets(r.spec.Attributes, planned, config), state, diagnostics)
	open := hasUnknown(config[part.Attribute]) || slices.ContainsFunc(part.After, func(dotted string) bool {
		return hasUnknown(getPath(planned, dotted))
	})
	if !open && !op.partRuns(part) {
		return
	}
	if state[part.Attribute] == nil && r.isFirst(op, part) {
		if added := r.addedBefore(op, part); added != "" {
			diagnostics.AddAttributeError(diagnosticPath(r.spec.Attributes, part.Attribute),
				fmt.Sprintf("First `%s` Together With New `%s`", part.Attribute, added), fmt.Sprintf(
					"This metorial_%s never had a `%s`. Until it has one, everybody with access could use everything that is new in `%s`. "+
						"Apply `%s` first, with `%s` as it is now. Change `%s` in a second apply.",
					r.name, part.Attribute, added, part.Attribute, added, added))
			return
		}
	}
	if part.Preview == nil {
		return
	}

	delete(memory.Previewed, part.Attribute)
	if !open {
		if breaking, ok := r.preview(op, part); ok {
			if memory.Previewed == nil {
				memory.Previewed = map[string]bool{}
			}
			memory.Previewed[part.Attribute] = breaking
		}
	}
	diagnostics.Append(private.SetKey(ctx, privateKey, memory.bytes())...)
}

// isFirst says that the part was never set, neither by Terraform nor by somebody else.
func (r *genericResource) isFirst(op *operation, part *spec.Part) bool {
	if part.Set.Wait == nil {
		return false
	}
	response, err := op.request(r.partRead(part), nil)
	return (err == nil || client.IsNotFound(err)) && resolve(response, part.Set.Wait.Path) == nil
}

// addedBefore finds a list the part depends on that gets something new in the same apply.
func (r *genericResource) addedBefore(op *operation, part *spec.Part) string {
	for _, dotted := range part.After {
		attribute, _ := findAttribute(r.spec.Attributes, dotted)
		if attribute == nil || attribute.Element == nil {
			continue
		}
		wanted := getPath(op.wanted, dotted)
		if isUnknown(wanted) {
			return dotted
		}
		before := asList(getPath(op.prior, dotted))
		if slices.ContainsFunc(asList(wanted), func(item any) bool {
			return !(comparer{}).contains(attribute.Element, before, item)
		}) {
			return dotted
		}
	}
	return ""
}

// preview shows what the API says about a change before it is made. It returns whether that takes
// something away from people, and false if it couldn't be checked or can't be done.
func (r *genericResource) preview(op *operation, part *spec.Part) (breaking, ok bool) {
	preview := part.Preview
	body, sources, err := op.body(preview.Call.Body, spec.SendAll)
	if err != nil {
		op.report(err, sources)
		return false, false
	}
	request, err := op.builder.request(&preview.Call, nil)
	if err != nil {
		op.report(err, nil)
		return false, false
	}
	request.Body = body

	response, err := op.client.Do(op.ctx, request)
	if err != nil {
		var apiError *client.Error
		if errors.As(err, &apiError) && apiError.Status == 400 {
			op.report(err, sources)
			return false, false
		}
		op.diagnostics.AddWarning(fmt.Sprintf("`%s` Wasn't Checked", part.Attribute), err.Error())
		return false, false
	}

	at := diagnosticPath(r.spec.Attributes, part.Attribute)
	warnings, failed := []string{}, false
	for _, problem := range asList(resolve(response, preview.Problems)) {
		message := problemText(problem)
		if resolve(problem, "severity") != "error" {
			warnings = append(warnings, "- "+message)
			continue
		}
		place := at
		path, _ := resolve(problem, "path").(string)
		if attribute := problemSource(path, sources); attribute != "" {
			place = diagnosticPath(r.spec.Attributes, attribute)
		}
		op.diagnostics.AddAttributeError(place, fmt.Sprintf("Problem in `%s`", part.Attribute), message)
		failed = true
	}
	if len(warnings) > 0 {
		op.diagnostics.AddAttributeWarning(at, fmt.Sprintf("Problems in `%s`", part.Attribute), strings.Join(warnings, "\n"))
	}
	if failed {
		return false, false
	}

	breaking = resolve(response, preview.Breaking) == true
	if breaking {
		lines := []string{"This takes something away from people who use it today."}
		for _, change := range asList(resolve(response, joinPath(parentOf(preview.Breaking), "changes"))) {
			if resolve(change, "breaking") == true {
				lines = append(lines, "- "+changeText(change))
			}
		}
		op.diagnostics.AddAttributeWarning(at, "Breaking Change", strings.Join(lines, "\n"))
	}
	return breaking, true
}

// setPart sets a part of a resource that exists. What takes something away is only confirmed if the
// plan could show it.
//
// Terraform plans once more right before it applies, with everything known, and only what that plan
// remembers gets here. Whether the plan that somebody approved could check the part has to be found
// out in another way: it couldn't if the part has something that was only made in this run.
func (r *genericResource) setPart(op *operation, part *spec.Part, memory remembered) stepResult {
	if part.Preview == nil {
		return op.run(&part.Set, r.partRead(part))
	}

	breaking, checked := memory.Previewed[part.Attribute]
	if !checked {
		before := op.diagnostics.ErrorsCount()
		breaking, _ = r.preview(op, part)
		if op.diagnostics.ErrorsCount() > before {
			return stepFailed
		}
	}
	if !breaking {
		return op.run(&part.Set, r.partRead(part))
	}

	unseen := !checked || r.learned.has(getPath(op.wanted, part.Attribute))
	for _, dotted := range part.After {
		unseen = unseen || r.learned.has(getPath(op.wanted, dotted))
	}
	if unseen {
		op.diagnostics.AddAttributeError(diagnosticPath(r.spec.Attributes, part.Attribute), "Not Applied Yet", fmt.Sprintf(
			"The plan couldn't check `%s`, because something in it wasn't known yet, and the change takes something away from people. "+
				"Run it again: the next plan shows what.", part.Attribute))
		return stepFailed
	}
	return op.run(&part.Set, r.partRead(part), part.Preview.Confirm)
}

// problemText is the message of a problem with the place it is about.
func problemText(problem any) string {
	message, _ := resolve(problem, "message").(string)
	if path, _ := resolve(problem, "path").(string); path != "" {
		message += " (" + path + ")"
	}
	return message
}

// problemSource finds the attribute for the path of a problem, which counts from the config inside the body.
func problemSource(path string, sources fieldSources) string {
	if path == "" {
		return ""
	}
	for _, prefix := range []string{"config.", ""} {
		names := []any{}
		for _, name := range strings.Split(prefix+path, ".") {
			names = append(names, name)
		}
		if attribute, _ := sourceOf(names, sources); attribute != "" {
			return attribute
		}
	}
	return ""
}

// changeText describes a change with what the API says about it, like `tool removed: search`.
func changeText(change any) string {
	kind, _ := resolve(change, "kind").(string)
	text := strings.ReplaceAll(kind, "_", " ")
	for _, field := range []string{"exposed_name", "audience_name", "integration_provider_id", "from"} {
		if name, _ := resolve(change, field).(string); name != "" {
			return text + ": " + name
		}
	}
	return text
}

// withSecrets puts the write-only values, which only the config has, into the plan.
func withSecrets(all attributes, planned, config object) object {
	result := object{}
	for name, attribute := range all {
		value := planned[name]
		switch {
		case attribute.WriteOnly != nil:
			value = config[name]
		case attribute.IsUntyped() || !isSet(value):
		case attribute.Type.Type == "object":
			value = withSecrets(attribute.Attributes, asObject(value), asObject(config[name]))
		case attribute.Type.Type == "list" && attribute.Element.Type == "object":
			elements, others := []any{}, asList(config[name])
			for i, element := range asList(value) {
				if i < len(others) && isSet(element) {
					element = withSecrets(attribute.Element.Attributes, asObject(element), asObject(others[i]))
				}
				elements = append(elements, element)
			}
			value = elements
		}
		result[name] = value
	}
	return result
}

// learn remembers what became known by applying this resource.
func (r *genericResource) learn(planned, result tftypes.Value) {
	before, _ := fromTerraform(r.spec.Attributes, planned)
	after, _ := fromTerraform(r.spec.Attributes, result)
	if r.learned != nil && before != nil && after != nil {
		r.learned.add(before, after)
	}
}

func (r *genericResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer func() { r.learn(req.Plan.Raw, resp.State.Raw) }()

	planned := r.values(req.Plan.Raw, &resp.Diagnostics)
	config := r.values(req.Config.Raw, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	op := r.operation(ctx, "Creating", withSecrets(r.spec.Attributes, planned, config), nil, &resp.Diagnostics)
	if op == nil || !r.isUnique(op) {
		return
	}

	create := &r.spec.Operations.Create
	done := op.run(create, &r.spec.Operations.Read)
	if done == stepFailed && len(op.results) == 0 {
		return
	}

	if id := op.newID(); id != "" {
		op.wanted["id"] = id
	}
	if !isSet(op.wanted["id"]) {
		resp.Diagnostics.AddError(op.title, "The API returned no ID. Look for the new resource in the dashboard, it may be there.")
		return
	}
	planned["id"] = op.wanted["id"]
	save := func(value object) { resp.State.Raw = toTerraform(r.spec.Attributes, known(value).(object)) }
	save(planned)
	if done != stepDone {
		return
	}

	for i := range r.spec.Operations.AfterCreate {
		if op.run(&r.spec.Operations.AfterCreate[i], &r.spec.Operations.Read) >= stepFailed {
			return
		}
	}
	for i := range r.spec.Parts {
		part := &r.spec.Parts[i]
		// Nobody uses what was just made, so its part can't take anything away from them.
		confirm := []string{}
		if part.Preview != nil && part.Preview.Confirm != "" {
			confirm = append(confirm, part.Preview.Confirm)
		}
		if op.partRuns(part) && op.run(&part.Set, r.partRead(part), confirm...) >= stepFailed {
			return
		}
	}

	memory := remembered{}
	if r.filesRun(op) {
		files, ok := r.syncFiles(op, nil)
		if !ok {
			return
		}
		memory.Files = files
	}

	if result, ok := r.settled(op, planned); ok {
		save(result)
		memory.Parts = op.seen
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateKey, memory.bytes())...)
	}
}

// fingerprint identifies what the API returns for a part.
func (r *genericResource) fingerprint(part *spec.Part, responses map[string]any) string {
	values := []any{}
	var visit func(a *spec.Attribute, name, base string)
	visit = func(a *spec.Attribute, name, base string) {
		path := a.Read.Path
		if path == "" && base != "" {
			path = joinPath(base, name)
		}
		if a.Read.Never || a.WriteOnly != nil {
			return
		}
		if a.Type.Type == "object" && path == "" {
			for _, child := range spec.SortedKeys(a.Attributes) {
				visit(a.Attributes[child], child, "")
			}
			return
		}
		values = append(values, resolve(responses[part.Source], path))
	}
	visit(r.spec.Attributes[part.Attribute], part.Attribute, "")

	data, _ := json.Marshal(values)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// warnUnsupported says why the API can't return a part as a config: somebody made something in the
// dashboard that a config can't express.
func (r *genericResource) warnUnsupported(op *operation, part *spec.Part, response any) {
	lines := []string{}
	for _, reason := range asList(resolve(response, "unsupported")) {
		lines = append(lines, "- "+problemText(reason))
	}
	if len(lines) > 0 {
		op.diagnostics.AddAttributeWarning(diagnosticPath(r.spec.Attributes, part.Attribute),
			fmt.Sprintf("`%s` Has Something That a Config Can't Express", part.Attribute),
			"It was changed outside of Terraform, so the plan shows all of it as changed. Applying replaces it.\n\n"+strings.Join(lines, "\n"))
	}
}

// isUnsettled says that a part is still worked on, or that this failed. The API then returns what was
// there before.
func isUnsettled(part *spec.Part, response any) bool {
	if part.Set.Wait == nil {
		return false
	}
	status := resolve(response, part.Set.Wait.Path)
	return status != nil && !slices.Contains(part.Set.Wait.Until, queryText(status))
}

func (r *genericResource) partRead(part *spec.Part) *spec.Call {
	if read := r.spec.Reads[part.Source]; read != nil {
		return &read.Call
	}
	return &r.spec.Operations.Read
}

// isUnique fails with the import command if the resource exists already.
func (r *genericResource) isUnique(op *operation) bool {
	unique := r.spec.Unique
	if unique == nil {
		return true
	}
	request, err := op.builder.request(&unique.List, nil)
	if err != nil {
		op.report(err, nil)
		return false
	}

	var existing string
	err = op.client.List(op.ctx, request, func(item any) bool {
		if isGone(r.spec.Gone, item) || !r.matches(op, item, unique.Match) {
			return true
		}
		if unique.Except != nil && resolve(item, unique.Except.Path) == unique.Except.Value {
			return true
		}
		existing, _ = resolve(item, r.spec.Attributes["id"].Read.Path).(string)
		return existing == ""
	})
	if err != nil {
		op.report(err, nil)
		return false
	}
	if existing == "" {
		return true
	}

	parts := []string{}
	for _, name := range r.spec.ImportID[:len(r.spec.ImportID)-1] {
		parts = append(parts, queryText(op.wanted[name]))
	}
	id := strings.Join(append(parts, existing), "/")
	op.diagnostics.AddError(fmt.Sprintf("metorial_%s Exists Already", r.name), fmt.Sprintf(
		"There is one with the same %s. To manage it, import it first:\n\n"+
			"  terraform import metorial_%s.<name> %s\n\n"+
			"or with OpenTofu:\n\n  tofu import metorial_%s.<name> %s",
		quote(r.setNames(op, unique.Match)), r.name, id, r.name, id))
	return false
}

func (r *genericResource) setNames(op *operation, names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return !isSet(op.wanted[name]) })
}

func (r *genericResource) matches(op *operation, item any, names []string) bool {
	skip := unreadIn(r.spec, item)
	read := &reader{ctx: op.ctx, client: op.client, responses: map[string]any{"": item}}
	for _, name := range names {
		attribute := r.spec.Attributes[name]
		if attribute == nil || attribute.Read.Never || skip[name] {
			continue
		}
		wanted := known(op.wanted[name])
		value := read.attribute(name, attribute, wanted, place{path: name, response: item, readable: true})
		if !equal(&attribute.Type, wanted, value) {
			return false
		}
	}
	return true
}

// unreadIn has the attributes that this response can't tell.
func unreadIn(r *spec.Resource, response any) map[string]bool {
	result := map[string]bool{}
	for _, rule := range r.Unread {
		if value, _ := resolve(response, rule.Path).(string); value == rule.Value {
			for _, dotted := range rule.Attributes {
				result[dotted] = true
			}
		}
	}
	return result
}

var errGone = errors.New("it doesn't exist any more")

// current reads the resource. Where the API can't tell, the values come from `prior`.
func (r *genericResource) current(op *operation, prior object, memory remembered) (object, error) {
	response, err := op.request(&r.spec.Operations.Read, nil)
	if isMissing(err) {
		return nil, errGone
	}
	if err != nil {
		return nil, err
	}
	if isGone(r.spec.Gone, response) {
		return nil, errGone
	}
	if requires := r.spec.Requires; requires != nil && resolve(response, requires.Path) == nil {
		return nil, errors.New(requires.Message)
	}

	responses, err := fetch(op, &r.spec.Operations.Read, r.spec.Reads, response)
	if err != nil {
		return nil, err
	}

	keep := unreadIn(r.spec, response)
	for _, name := range r.spec.ImportID {
		if isSet(prior[name]) {
			keep[name] = true
		}
	}
	op.seen = map[string]string{}
	for i := range r.spec.Parts {
		part := &r.spec.Parts[i]
		name := part.Attribute
		if memory.Unread {
			r.warnUnsupported(op, part, responses[part.Source])
			continue
		}
		if prior[name] == nil {
			keep[name] = true
			continue
		}
		op.seen[name] = r.fingerprint(part, responses)
		if op.seen[name] != memory.Parts[name] {
			r.warnUnsupported(op, part, responses[part.Source])
		}
		if op.seen[name] == memory.Parts[name] || isUnsettled(part, responses[part.Source]) {
			keep[name] = true
		}
	}
	for _, dotted := range memory.Unfinished {
		keep[dotted] = true
	}

	read := &reader{ctx: op.ctx, client: op.client, responses: responses, keep: keep}
	result := read.all(r.spec.Attributes, prior)
	return result, read.err
}

// settled reads what is there after a write. A plan can't be corrected any more, so a value that
// differs from it is only a warning, and the next plan shows it.
func (r *genericResource) settled(op *operation, planned object) (object, bool) {
	whole := &spec.Type{Type: "object", Attributes: r.spec.Attributes}

	for attempt := 1; ; attempt++ {
		actual, err := r.current(op, planned, remembered{})
		last := attempt == settleAttempts
		if err != nil && (last || !errors.Is(err, errGone)) {
			op.diagnostics.AddError(op.title, "It was saved, but reading it back failed: "+err.Error())
			return nil, false
		}

		if err == nil {
			value, different := merge(whole, planned, actual, "")
			different = slices.DeleteFunc(different, r.inPart)
			if len(different) == 0 || last {
				for _, dotted := range different {
					op.diagnostics.AddAttributeWarning(diagnosticPath(r.spec.Attributes, dotted), "Different Value",
						r.difference(dotted, planned, actual))
				}
				return value.(object), true
			}
		}

		if err := client.Sleep(op.ctx, time.Duration(attempt)*op.client.ReadRetryDelay/2); err != nil {
			op.diagnostics.AddError(op.title, "It was saved, but reading it back was stopped.")
			return nil, false
		}
	}
}

func (r *genericResource) inPart(dotted string) bool {
	return slices.ContainsFunc(r.spec.Parts, func(part spec.Part) bool {
		return dotted == part.Attribute || strings.HasPrefix(dotted, part.Attribute+".")
	})
}

func (r *genericResource) difference(dotted string, planned, actual object) string {
	if attribute, _ := findAttribute(r.spec.Attributes, dotted); attribute == nil || isSensitive(attribute) ||
		attribute.Type.Type == "object" {
		return fmt.Sprintf("The API saved `%s` with another value than the one in the plan.", dotted)
	}
	return fmt.Sprintf("The API saved `%s` as %s instead of %s.",
		dotted, describe(getPath(actual, dotted)), describe(getPath(planned, dotted)))
}

func (r *genericResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	state := r.values(req.State.Raw, &resp.Diagnostics)
	memory := recall(ctx, req.Private, &resp.Diagnostics)
	if state == nil || resp.Diagnostics.HasError() {
		return
	}

	op := r.operation(ctx, "Reading", state, state, &resp.Diagnostics)
	if op == nil {
		return
	}
	result, err := r.current(op, state, memory)
	if errors.Is(err, errGone) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		op.report(err, nil)
		return
	}

	if err := r.refreshFiles(op, state, result, &memory); err != nil {
		op.report(err, nil)
		return
	}

	resp.State.Raw = toTerraform(r.spec.Attributes, result)
	if memory.Unread || memory.Files != nil {
		memory.Unread = false
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateKey, memory.bytes())...)
	}
}

func (r *genericResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	defer func() { r.learn(req.Plan.Raw, resp.State.Raw) }()

	planned := r.values(req.Plan.Raw, &resp.Diagnostics)
	config := r.values(req.Config.Raw, &resp.Diagnostics)
	state := r.values(req.State.Raw, &resp.Diagnostics)
	memory := recall(ctx, req.Private, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	op := r.operation(ctx, "Updating", withSecrets(r.spec.Attributes, planned, config), state, &resp.Diagnostics)
	if op == nil {
		return
	}

	before := memory.Parts

	// applied is what the API really took so far.
	applied := object{}
	for name, value := range state {
		applied[name] = value
	}

	type task struct {
		step *spec.Step
		part *spec.Part
	}
	tasks := []task{}
	for i := range r.spec.Operations.Update {
		tasks = append(tasks, task{step: &r.spec.Operations.Update[i]})
	}
	for i := range r.spec.Parts {
		part := &r.spec.Parts[i]
		if op.partRuns(part) {
			tasks = append(tasks, task{step: &part.Set, part: part})
		}
	}

	for _, task := range tasks {
		var outcome stepResult
		var sent []string
		if task.part == nil {
			outcome, sent = op.run(task.step, &r.spec.Operations.Read), r.sentBy(task.step)
		} else {
			outcome, sent = r.setPart(op, task.part, memory), []string{task.part.Attribute}
		}

		if outcome == stepDone {
			for _, dotted := range sent {
				copyPath(applied, planned, dotted)
			}
			continue
		}
		if outcome == stepSkipped {
			continue
		}

		if outcome == stepUnfinished {
			memory.Unfinished = sent
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateKey, memory.bytes())...)
		}
		op.wanted = applied
		if actual, err := r.current(op, applied, memory); err == nil {
			applied = actual
		}
		resp.State.Raw = toTerraform(r.spec.Attributes, known(applied).(object))
		return
	}

	files := memory.Files
	if r.spec.Files != nil && !isSet(planned[r.spec.Files.Attribute]) {
		files = nil
	}
	if r.filesRun(op) {
		var ok bool
		if files, ok = r.syncFiles(op, files); !ok {
			for name, value := range planned {
				applied[name] = value
			}
			if actual, err := r.current(op, applied, memory); err == nil {
				applied = actual
			}
			applied[sourceHashOf(r.spec.Attributes)] = nil
			resp.State.Raw = toTerraform(r.spec.Attributes, known(applied).(object))
			memory.Files = files
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateKey, memory.bytes())...)
			return
		}
	}

	result, ok := r.settled(op, planned)
	if !ok {
		resp.State.Raw = toTerraform(r.spec.Attributes, known(applied).(object))
		return
	}
	resp.State.Raw = toTerraform(r.spec.Attributes, result)

	// A part that wasn't set now may have been changed by somebody else, so it keeps what it had.
	memory = remembered{Parts: op.seen, Files: files}
	for name := range op.seen {
		if set := slices.ContainsFunc(tasks, func(t task) bool { return t.part != nil && t.part.Attribute == name }); !set {
			memory.Parts[name] = before[name]
		}
	}
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateKey, memory.bytes())...)
}

// sentBy has the attributes that a step brings to the API, with their versions and hashes.
func (r *genericResource) sentBy(step *spec.Step) []string {
	result := []string{}
	add := func(dotted string) {
		if strings.HasPrefix(dotted, "./") || dotted == "id" {
			return
		}
		attribute, siblings := findAttribute(r.spec.Attributes, dotted)
		if attribute == nil {
			return
		}
		result = append(result, dotted)
		if attribute.WriteOnly != nil {
			result = append(result, attribute.WriteOnly.Version)
		}
		if hash := sourceHashOf(siblings); attribute.Codec == spec.CodecSourceDir && hash != "" {
			result = append(result, sibling(dotted, hash))
		}
	}

	var visit func(node *spec.Node)
	visit = func(node *spec.Node) {
		for _, dotted := range []string{node.Attr, node.Each} {
			if dotted != "" {
				add(dotted)
			}
		}
		for _, child := range node.Object {
			visit(child)
		}
		for _, variant := range node.OneOf {
			for _, dotted := range variant.Has {
				add(dotted)
			}
			visit(variant.Node)
		}
	}
	for _, node := range step.Body {
		visit(node)
	}

	for _, dotted := range step.When {
		// `removed` and `added` are two steps. Only after the last one the list is as planned.
		if !changesList(step, dotted) {
			add(dotted)
		}
	}
	return result
}

func changesList(step *spec.Step, dotted string) bool {
	for _, node := range step.Body {
		if node.Removed == dotted || node.Added == dotted {
			return true
		}
	}
	return false
}

func (r *genericResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	state := r.values(req.State.Raw, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	op := r.operation(ctx, "Deleting", state, state, &resp.Diagnostics)
	if op == nil {
		return
	}

	_, err := op.request(&r.spec.Operations.Delete, nil)
	if err == nil || isMissing(err) {
		return
	}
	if _, readError := r.current(op, state, remembered{}); errors.Is(readError, errGone) {
		return
	}
	op.report(err, nil)
}

func (r *genericResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != len(r.spec.ImportID) || slices.Contains(parts, "") {
		wanted := make([]string, len(r.spec.ImportID))
		for i, name := range r.spec.ImportID {
			wanted[i] = "<" + name + ">"
		}
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf(
			"The import ID of a metorial_%s is %s, but got %q.", r.name, strings.Join(wanted, "/"), req.ID))
		return
	}

	state := object{}
	for i, name := range r.spec.ImportID {
		state[name] = parts[i]
	}
	resp.State.Raw = toTerraform(r.spec.Attributes, state)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateKey, remembered{Imported: true, Unread: true}.bytes())...)
}
