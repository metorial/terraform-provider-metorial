// Package acceptance tests the resources against a real API. A resource needs only configs in
// cases/<name>, see cases/README.md.
package acceptance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/metorial/terraform-provider-metorial/internal/client"
	"github.com/metorial/terraform-provider-metorial/internal/provider"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

func TestMain(m *testing.M) {
	if os.Getenv("TF_ACC_TERRAFORM_PATH") == "" {
		for _, name := range []string{"terraform", "tofu"} {
			if path, err := exec.LookPath(name); err == nil {
				os.Setenv("TF_ACC_TERRAFORM_PATH", path)
				break
			}
		}
	}
	if strings.HasSuffix(os.Getenv("TF_ACC_TERRAFORM_PATH"), "tofu") {
		os.Setenv("TF_ACC_PROVIDER_HOST", "registry.opentofu.org")
	}
	os.Exit(m.Run())
}

func embedded(t *testing.T) *spec.Spec {
	t.Helper()
	result, err := spec.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// TestCases needs no API: it checks that the configs cover every attribute.
func TestCases(t *testing.T) {
	all := embedded(t)
	for _, name := range spec.SortedKeys(all.Resources) {
		t.Run(name, func(t *testing.T) {
			current := loadCase(t, name, all.Resources[name])
			if current == nil {
				t.Skip("there are no acceptance configs in cases/" + name)
			}
			for _, problem := range current.problems() {
				t.Error(problem)
			}
		})
	}

	folders, err := os.ReadDir(casesFolder)
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range folders {
		if folder.IsDir() && folder.Name() != "data" && all.Resources[folder.Name()] == nil {
			t.Errorf("cases/%s belongs to no resource", folder.Name())
		}
	}
}

func connect(t *testing.T) *client.Client {
	t.Helper()
	result, err := client.New(client.Config{
		APIKey:     os.Getenv("METORIAL_API_KEY"),
		APIHost:    os.Getenv("METORIAL_API_HOST"),
		InstanceID: os.Getenv("METORIAL_INSTANCE_ID"),
		APIVersion: embedded(t).APIVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestAcc(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("set TF_ACC=1, METORIAL_API_KEY and METORIAL_API_HOST to test against a real API")
	}
	all := embedded(t)
	api := connect(t)

	for _, name := range spec.SortedKeys(all.Resources) {
		current := loadCase(t, name, all.Resources[name])
		if current == nil {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Run("attributes", func(t *testing.T) { newRun(t, api, current).attributes() })
			t.Run("minimal", func(t *testing.T) { newRun(t, api, current).minimal() })
			for _, variant := range spec.SortedKeys(current.variants) {
				t.Run(variant, func(t *testing.T) { newRun(t, api, current).variant(current.variants[variant]) })
			}
		})
	}
}

// run collects the steps of one test. Terraform plans again after each step and fails if anything is
// left to do, so a value that the API didn't take is noticed without a check of its own.
type run struct {
	*testCase
	t         *testing.T
	api       *client.Client
	variables config.Variables
	declared  string
	address   string
	secret    string
	state     map[string]string
	steps     []resource.TestStep
}

func newRun(t *testing.T, api *client.Client, current *testCase) *run {
	secret := "secret-" + acctest.RandString(16)
	variables, declared := variablesFor(t, current.text(), current.folder, secret)
	return &run{
		testCase: current, t: t, api: api, address: "metorial_" + current.name + ".test",
		variables: variables, declared: declared, secret: secret,
	}
}

func variablesFor(t *testing.T, text, folder, secret string) (config.Variables, string) {
	found, missing := fixtures(text)
	if len(missing) > 0 {
		t.Skip("needs " + strings.Join(missing, ", "))
	}
	variables := config.Variables{
		"run":    config.StringVariable(acctest.RandString(8)),
		"folder": config.StringVariable(folder),
		"secret": config.StringVariable(secret),
	}
	declared := ""
	for _, name := range spec.SortedKeys(found) {
		variables[name] = config.StringVariable(found[name])
		declared += fmt.Sprintf("variable %q { type = string }\n", name)
	}
	return variables, declared
}

func (r *run) attributes() {
	current := slices.Clone(r.full)
	r.apply(current, plancheck.ResourceActionCreate, "create")

	names := []string{}
	for _, change := range r.changed {
		if r.isVersion(change.name) {
			continue
		}
		names = append(names, change.name)
		if change.withNext {
			continue
		}
		if version := r.versionOf(change.name); version != "" {
			names = append(names, version)
		}
		action := plancheck.ResourceActionUpdate
		for _, name := range names {
			current[slices.IndexFunc(current, func(s setting) bool { return s.name == name })] = *find(r.changed, name)
			if r.resource.Attributes[name].OnChange == "replace" {
				action = plancheck.ResourceActionReplace
			}
		}
		r.apply(current, action, "change "+strings.Join(names, ", "))
		names = []string{}
	}
	r.importIt(current)

	action := plancheck.ResourceActionUpdate
	for _, attribute := range r.changed {
		if r.resource.Attributes[attribute.name].OnChange == "replace" {
			action = plancheck.ResourceActionReplace
		}
	}
	current = slices.Clone(r.full)
	r.apply(current, action, "change everything back")

	for _, cleared := range slices.Backward(r.full) {
		attribute := r.resource.Attributes[cleared.name]
		if attribute.Mode == spec.Required || r.isAlternative(cleared.name) || r.isVersion(cleared.name) {
			continue
		}
		version := r.versionOf(cleared.name)
		current = slices.DeleteFunc(current, func(s setting) bool { return s.name == cleared.name || s.name == version })

		action := plancheck.ResourceActionUpdate
		if attribute.Mode == spec.OptionalComputed {
			// Without a value in the config, the API decides, and it keeps what it has.
			action = plancheck.ResourceActionNoop
		} else if attribute.OnChange == "replace" || attribute.OnChange == "replace_on_clear" {
			action = plancheck.ResourceActionReplace
		}
		r.apply(current, action, "clear "+cleared.name)
	}

	r.deleteOutside(r.full)
	r.test()
}

func (r *run) minimal() {
	r.apply(r.testCase.minimal(), plancheck.ResourceActionCreate, "create")
	r.importIt(r.testCase.minimal())

	action := plancheck.ResourceActionUpdate
	for _, setting := range r.full {
		attribute := r.resource.Attributes[setting.name]
		if attribute.OnChange == "replace" && attribute.Mode == spec.OptionalComputed {
			// The API may have picked the same value already.
			action = ""
			break
		}
		before := find(r.testCase.minimal(), setting.name)
		if attribute.OnChange == "replace" && (before == nil || before.expression != setting.expression) {
			action = plancheck.ResourceActionReplace
		}
	}
	if len(r.full) > len(r.testCase.minimal()) {
		r.apply(r.full, action, "set everything")
	}
	r.test()
}

func (r *run) variant(settings []setting) {
	r.apply(settings, plancheck.ResourceActionCreate, "create")
	r.importIt(settings)
	r.test()
}

func (r *run) apply(settings []setting, action plancheck.ResourceActionType, what string) {
	checks := []plancheck.PlanCheck{noSecret{r.secret}}
	if action != "" {
		checks = append(checks, plancheck.ExpectResourceAction(r.address, action))
	}
	r.steps = append(r.steps, resource.TestStep{
		PreConfig:       func() { r.t.Log(what) },
		Config:          r.declared + r.config(settings),
		ConfigVariables: r.variables,
		ConfigPlanChecks: resource.ConfigPlanChecks{
			PreApply: checks,
		},
		Check: r.remember,
	})
}

func (r *run) remember(state *terraform.State) error {
	found := state.RootModule().Resources[r.address]
	if found == nil {
		return fmt.Errorf("%s isn't in the state", r.address)
	}
	r.state = found.Primary.Attributes

	for address, one := range state.RootModule().Resources {
		for name, value := range one.Primary.Attributes {
			if strings.Contains(value, r.secret) {
				return fmt.Errorf("the secret is in the state, in %s.%s", address, name)
			}
		}
	}
	return nil
}

// noSecret fails if a plan contains a secret anywhere but in the variables it was started with.
type noSecret struct{ secret string }

func (n noSecret) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for name, part := range map[string]any{
		"changes": req.Plan.ResourceChanges, "planned values": req.Plan.PlannedValues,
		"prior state": req.Plan.PriorState, "drift": req.Plan.ResourceDrift,
	} {
		data, err := json.Marshal(part)
		if err != nil {
			resp.Error = err
		} else if strings.Contains(string(data), n.secret) {
			resp.Error = fmt.Errorf("the secret is in the plan, in the %s", name)
		}
	}
}

func (r *run) importIt(settings []setting) {
	unread := []string{}
	for _, name := range spec.SortedKeys(r.resource.Attributes) {
		if !slices.Contains(r.resource.ImportID, name) {
			unread = append(unread, notImported(name, r.resource.Attributes[name])...)
		}
	}
	for _, rule := range r.resource.Unread {
		// `skill_plugin` is what the response says if `skill_plugin_id` is set.
		if find(settings, rule.Value+"_id") != nil {
			unread = append(unread, rule.Attributes...)
		}
	}
	for _, part := range r.resource.Parts {
		// The API fills in defaults, and without a config nobody can tell them from what was set.
		unread = append(unread, part.Attribute)
	}
	id := func(*terraform.State) (string, error) {
		parts := []string{}
		for _, name := range r.resource.ImportID {
			parts = append(parts, r.state[name])
		}
		return strings.Join(parts, "/"), nil
	}

	r.steps = append(r.steps, resource.TestStep{
		PreConfig:               func() { r.t.Log("import") },
		Config:                  r.declared + r.config(settings),
		ConfigVariables:         r.variables,
		ResourceName:            r.address,
		ImportState:             true,
		ImportStateIdFunc:       id,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: unread,
	})
	if len(unread) == 0 {
		// This one also fails if the plan after the import isn't empty.
		r.steps = append(r.steps, resource.TestStep{
			PreConfig:         func() { r.t.Log("import with a block") },
			Config:            r.declared + r.config(settings),
			ConfigVariables:   r.variables,
			ResourceName:      r.address,
			ImportState:       true,
			ImportStateKind:   resource.ImportBlockWithID,
			ImportStateIdFunc: id,
		})
	}
}

func notImported(path string, attribute *spec.Attribute) []string {
	if attribute.Read.Never || attribute.WriteOnly != nil {
		return []string{path}
	}
	result := []string{}
	if attribute.Type.Type == "object" {
		for _, name := range spec.SortedKeys(attribute.Attributes) {
			result = append(result, notImported(path+"."+name, attribute.Attributes[name])...)
		}
	}
	return result
}

func (r *run) deleteOutside(settings []setting) {
	r.apply(settings, plancheck.ResourceActionCreate, "delete outside of Terraform")
	r.steps[len(r.steps)-1].PreConfig = func() {
		r.t.Log("delete outside of Terraform")
		if _, err := r.call(&r.resource.Operations.Delete); err != nil {
			r.t.Fatal(err)
		}
	}
}

func (r *run) call(call *spec.Call) (any, error) {
	path := call.Path
	for name, value := range r.state {
		path = strings.ReplaceAll(path, "{"+name+"}", value)
	}
	return r.api.Do(context.Background(), client.Request{Method: call.Method, Path: path})
}

func factories(t *testing.T) map[string]func() (tfprotov6.ProviderServer, error) {
	factory, err := provider.New("test")
	if err != nil {
		t.Fatal(err)
	}
	return map[string]func() (tfprotov6.ProviderServer, error){
		"metorial": providerserver.NewProtocol6WithError(factory()),
	}
}

// TestAccData runs the configs in cases/data. Each finds the same thing in every way its data source
// knows, in blocks that have the name of the attribute it is found by.
func TestAccData(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("set TF_ACC=1, METORIAL_API_KEY and METORIAL_API_HOST to test against a real API")
	}
	all := embedded(t)
	for _, name := range spec.SortedKeys(all.DataSources) {
		t.Run(name, func(t *testing.T) {
			folder := filepath.Join(casesFolder, "data")
			text, err := os.ReadFile(filepath.Join(folder, name+".tf"))
			if err != nil {
				t.Skip("there is no config in cases/data/" + name + ".tf")
			}
			variables, declared := variablesFor(t, string(text), folder, "")
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: factories(t),
				Steps: []resource.TestStep{{
					Config:          declared + declarations + string(text),
					ConfigVariables: variables,
					Check: func(state *terraform.State) error {
						id := ""
						for _, by := range all.DataSources[name].By {
							found := state.RootModule().Resources["data.metorial_"+name+"."+by]
							if found == nil {
								return fmt.Errorf("it isn't tested by %s", by)
							}
							if id == "" {
								id = found.Primary.ID
							}
							if found.Primary.ID == "" || found.Primary.ID != id {
								return fmt.Errorf("by %s it found %q instead of %q", by, found.Primary.ID, id)
							}
						}
						return nil
					},
				}},
			})
		})
	}
}

// TestAccFull applies examples/full/main.tf with a provider and a skill that exist here.
func TestAccFull(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("set TF_ACC=1, METORIAL_API_KEY and METORIAL_API_HOST to test against a real API")
	}
	source, err := os.ReadFile("../../examples/full/main.tf")
	if err != nil {
		t.Fatal(err)
	}
	_, main, _ := strings.Cut(string(source), "variable \"github_client_secret\"")
	main = "variable \"github_client_secret\"" + main
	main = regexp.MustCompile(`(provider_id +=) "github"`).ReplaceAllString(main, "$1 var.oauth_provider")
	main = regexp.MustCompile(`(?s)(data "metorial_skill" "code_review" \{\s+)slug = "[^"]+"`).ReplaceAllString(main, "${1}id = var.skill")
	secret := "secret-" + acctest.RandString(16)
	variables, declared := variablesFor(t, main, "", secret)
	variables["github_client_secret"] = config.StringVariable(secret)
	for _, name := range []string{"run", "folder", "secret"} {
		delete(variables, name)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories(t),
		Steps: []resource.TestStep{{
			Config:           declared + main,
			ConfigVariables:  variables,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{noSecret{secret}}},
		}},
	})
}

func (r *run) test() {
	resource.Test(r.t, resource.TestCase{
		ProtoV6ProviderFactories: factories(r.t),
		Steps:                    r.steps,
		CheckDestroy:             r.isGone,
	})
}

func (r *run) isGone(*terraform.State) error {
	response, err := r.call(&r.resource.Operations.Read)
	if err != nil {
		var failure *client.Error
		if client.IsNotFound(err) || (errors.As(err, &failure) && failure.Status == http.StatusGone) {
			return nil
		}
		return err
	}
	if gone := r.resource.Gone; gone != nil {
		value := response
		for _, key := range strings.Split(gone.Path, ".") {
			fields, _ := value.(map[string]any)
			value = fields[key]
		}
		text, _ := value.(string)
		if slices.Contains(gone.Values, text) || (gone.Present && value != nil) {
			return nil
		}
	}
	return fmt.Errorf("%s still exists after destroy", r.address)
}
