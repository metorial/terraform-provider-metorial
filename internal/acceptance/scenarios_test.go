package acceptance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/metorial/terraform-provider-metorial/internal/client"
)

// scenario is a test of several resources together, or of changes made outside of Terraform.
type scenario struct {
	t         *testing.T
	api       *client.Client
	variables config.Variables
	header    string
	secret    string
	// ids are those of the last step, by address.
	ids map[string]string
}

func newScenario(t *testing.T, uses string) *scenario {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("set TF_ACC=1, METORIAL_API_KEY and METORIAL_API_HOST to test against a real API")
	}
	secret := "secret-" + acctest.RandString(16)
	variables, declared := variablesFor(t, uses, "", secret)
	return &scenario{
		t: t, api: connect(t), variables: variables, header: declared + declarations, secret: secret,
		ids: map[string]string{},
	}
}

func (s *scenario) call(method, path string, query url.Values, body any) map[string]any {
	s.t.Helper()
	result, err := s.api.Do(context.Background(), client.Request{Method: method, Path: path, Query: query, Body: body})
	if err != nil {
		s.t.Fatalf("%s %s: %s", method, path, err)
	}
	return result.(map[string]any)
}

func (s *scenario) step(text string, checks ...func()) resource.TestStep {
	return resource.TestStep{
		Config:           s.header + text,
		ConfigVariables:  s.variables,
		ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{noSecret{s.secret}}},
		Check: func(state *terraform.State) error {
			clear(s.ids)
			for address, one := range state.RootModule().Resources {
				s.ids[address] = one.Primary.ID
				for name, value := range one.Primary.Attributes {
					if strings.Contains(value, s.secret) {
						return fmt.Errorf("the secret is in the state, in %s.%s", address, name)
					}
				}
			}
			for _, check := range checks {
				check()
			}
			return nil
		},
	}
}

func (s *scenario) run(steps ...resource.TestStep) {
	resource.Test(s.t, resource.TestCase{ProtoV6ProviderFactories: factories(s.t), Steps: steps})
}

func (s *scenario) same(what string, before *string, now string) {
	s.t.Helper()
	if *before == "" {
		*before = now
	}
	if now == "" || now != *before {
		s.t.Errorf("%s was %s and is now %s", what, *before, now)
	}
}

func updates(step resource.TestStep, addresses ...string) resource.TestStep {
	for _, address := range addresses {
		step.ConfigPlanChecks.PreApply = append(step.ConfigPlanChecks.PreApply,
			plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate))
	}
	return step
}

func before(step resource.TestStep, do func()) resource.TestStep {
	step.PreConfig = do
	return step
}

func fails(step resource.TestStep, message string) resource.TestStep {
	step.ExpectError = regexp.MustCompile(message)
	return step
}

const firstProvider = `
resource "metorial_provider" "first" {
  provider_id = var.remote_provider
  name        = "First ${var.run}"
}
`

const secondProvider = `
resource "metorial_provider" "second" {
  provider_id = var.other_provider
  name        = "Second ${var.run}"
}
`

func connector(rest string) string {
	return "\nresource \"metorial_connector\" \"a\" {\n  name = \"Terraform ${var.run}\"\n" + rest + "\n}\n"
}

func (s *scenario) flow() map[string]any {
	return s.call("GET", "/connectors/"+s.ids["metorial_connector.a"]+"/flow", nil, nil)
}

func (s *scenario) flowConfig() string {
	result := s.call("GET", "/connectors/"+s.ids["metorial_connector.a"]+"/flow/config", nil, nil)
	data, _ := json.Marshal(result["config"])
	return string(data)
}

func (s *scenario) version() string {
	version, _ := s.flow()["current_version"].(map[string]any)
	id, _ := version["id"].(string)
	return id
}

func (s *scenario) blocks() string {
	document := s.flow()["draft"].(map[string]any)["document"].(map[string]any)
	ids := []string{}
	for _, node := range document["nodes"].([]any) {
		ids = append(ids, node.(map[string]any)["id"].(string))
	}
	slices.Sort(ids)
	return strings.Join(ids, " ")
}

// editDraft is what somebody does in the dashboard without publishing it.
func (s *scenario) editDraft() {
	flow := s.flow()
	draft := flow["draft"].(map[string]any)
	document := draft["document"].(map[string]any)
	request := ""
	for _, node := range document["nodes"].([]any) {
		if node := node.(map[string]any); node["type"] == "agent_request" {
			request = node["id"].(string)
		}
	}
	document["nodes"] = append(document["nodes"].([]any), map[string]any{
		"id": "guide_by_hand", "type": "instructions", "position": map[string]any{"x": 900, "y": 0},
		"config": map[string]any{"title": "By hand", "text": "Hello"},
	})
	document["edges"] = append(document["edges"].([]any), map[string]any{
		"id": "edge_by_hand", "kind": "context",
		"source": map[string]any{"nodeId": "guide_by_hand", "port": "context"},
		"target": map[string]any{"nodeId": request, "port": "context"},
	})
	s.call("PUT", "/connectors/"+s.ids["metorial_connector.a"]+"/flow/draft", nil, map[string]any{
		"draft": document, "expected_revision": draft["revision"],
	})
}

func TestAccScenarioFlow(t *testing.T) {
	s := newScenario(t, "var.remote_provider var.other_provider")
	audience := `
resource "metorial_portal" "a" {
  name = "Terraform ${var.run}"
}

resource "metorial_consumer_group" "a" {
  portal_id = metorial_portal.a.id
  name      = "Engineering"
}

resource "metorial_connector_audience_grant" "a" {
  connector_id      = metorial_connector.a.id
  audience_id       = metorial_connector.a.audience_ids["engineering"]
  consumer_group_id = metorial_consumer_group.a.id
}
`
	flow := func(limit int, rest string) string {
		return fmt.Sprintf(`
  flow = {
    %s
    everyone  = { middleware = [{ filter_tools = { show = [{ type = "tool_annotation", annotation = "read_only" }] } }] }
    audiences = [{
      key        = "engineering"
      name       = "Engineering"
      middleware = [{ rate_limit = { scope = "consumer", limit = %d, window_seconds = 60 } }]
    }]
  }`, rest, limit)
	}
	one := "provider_ids = [metorial_provider.first.id]\n"
	both := "provider_ids = [metorial_provider.first.id, metorial_provider.second.id]\n"
	rules := `providers = [{ provider_setup_id = metorial_provider.second.id, tools = { type = "filter", include = [{ type = "tool_keys", keys = ["echo"] }] } }]`

	var blocks, grant, id, config, version string
	changedVersion := func() {
		now := s.version()
		if now == version {
			t.Errorf("there is no new version of the flow, still %s", now)
		}
		version = now
	}
	sameVersion := func() { s.same("the version", &version, s.version()) }
	kept := func() {
		s.same("the blocks", &blocks, s.blocks())
		s.same("the grant", &grant, s.ids["metorial_connector_audience_grant.a"])
		s.same("the connector", &id, s.ids["metorial_connector.a"])
	}

	s.run(
		s.step(firstProvider+audience+connector(one+flow(120, "")), changedVersion, kept),
		updates(s.step(firstProvider+audience+connector(one+flow(60, "")), changedVersion, kept), "metorial_connector.a"),

		// Something in the dashboard isn't published.
		fails(before(s.step(firstProvider+audience+connector(one+flow(30, ""))), s.editDraft), `(?is)(unpublished|not published|aren.t\s+published)`),
		s.step(firstProvider+audience+connector(one+flow(30, "discard_draft = true")), changedVersion, kept),

		// A new provider and its rules at once.
		updates(s.step(firstProvider+secondProvider+audience+connector(both+flow(30, "discard_draft = true\n"+rules)), changedVersion, func() {
			if config := s.flowConfig(); !strings.Contains(config, `"echo"`) {
				t.Errorf("the rules of the new provider are missing in %s", config)
			}
			s.same("the grant", &grant, s.ids["metorial_connector_audience_grant.a"])
			config = s.flowConfig()
		}), "metorial_connector.a"),

		// Without `flow` it isn't managed any more, and stays.
		s.step(firstProvider+secondProvider+audience+connector(both), sameVersion, func() { s.same("the flow", &config, s.flowConfig()) }),
	)
}

func TestAccScenarioFirstFlow(t *testing.T) {
	s := newScenario(t, "var.remote_provider var.other_provider")
	flow := `flow = { everyone = { middleware = [{ trim_result = { max_chars = 500 } }] } }`
	var version, config string
	draw := func() {
		s.call("PUT", "/connectors/"+s.ids["metorial_connector.a"]+"/flow/config", nil, map[string]any{
			"config": map[string]any{"everyone": map[string]any{}, "agent": map[string]any{"instructions": "Drawn by hand"}},
		})
		version, config = s.version(), s.flowConfig()
	}
	plain := connector("provider_ids = [metorial_provider.first.id]")
	stays := func() {
		s.same("the version", &version, s.version())
		s.same("the flow", &config, s.flowConfig())
	}
	s.run(
		s.step(firstProvider+plain),
		fails(s.step(firstProvider+secondProvider+connector("provider_ids = [metorial_provider.first.id, metorial_provider.second.id]\n"+flow)),
			"First `flow` Together With New `provider_ids`"),
		// Drawn in the dashboard, without `flow` in the config.
		before(s.step(firstProvider+plain, stays), draw),
		s.step(firstProvider+strings.Replace(plain, "Terraform", "Renamed", 1), stays),
	)
}

// After an import the state has the defaults of the API, and the first plan shows them going away.
func TestAccScenarioImportedFlow(t *testing.T) {
	s := newScenario(t, "var.remote_provider")
	full := connector(`provider_ids = [metorial_provider.first.id]
  flow = {
    middleware = [
      { rate_limit = { scope = "consumer", limit = 5, window_seconds = 60 } },
      { redact_secrets = { pii = true } },
    ]
    audiences = [{ key = "engineering", name = "Engineering" }]
  }`)
	s.variables["connector"] = config.StringVariable("")
	s.header += "variable \"connector\" { type = string }\n"
	var version string
	same := func() { s.same("the version", &version, s.version()) }
	s.run(
		s.step(firstProvider+full, same, func() {
			s.variables["connector"] = config.StringVariable(s.ids["metorial_connector.a"])
		}),
		resource.TestStep{
			Config:          s.header + firstProvider + "removed {\n  from = metorial_connector.a\n  lifecycle {\n    destroy = false\n  }\n}\n",
			ConfigVariables: s.variables,
		},
		s.step(firstProvider+full+"import {\n  to = metorial_connector.a\n  id = var.connector\n}\n", same),
	)
}

// The grant gives the group access by itself, and the access takes that over.
func TestAccScenarioAccessAfterGrant(t *testing.T) {
	s := newScenario(t, "var.remote_provider")
	s.run(s.step(firstProvider + connector(`provider_ids = [metorial_provider.first.id]
  flow = { audiences = [{ key = "engineering", name = "Engineering" }] }`) + `
resource "metorial_portal" "a" {
  name = "Terraform ${var.run}"
}

resource "metorial_consumer_group" "a" {
  portal_id = metorial_portal.a.id
  name      = "Engineering"
}

resource "metorial_connector_audience_grant" "a" {
  connector_id      = metorial_connector.a.id
  audience_id       = metorial_connector.a.audience_ids["engineering"]
  consumer_group_id = metorial_consumer_group.a.id
}

resource "metorial_portal_access" "a" {
  depends_on        = [metorial_connector_audience_grant.a]
  portal_id         = metorial_portal.a.id
  consumer_group_id = metorial_consumer_group.a.id
  connector_id      = metorial_connector.a.id
}
`))
}

// Everything for a remote server, a function and a provider of the catalog in one apply. The setup
// is found by slug and is in two connectors.
func TestAccScenarioProviders(t *testing.T) {
	s := newScenario(t, "var.mcp_url var.catalog_slug var.oauth_provider var.oauth_provider_slug var.other_provider")
	folder := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		content, err := os.ReadFile(filepath.Join(casesFolder, "custom_provider", "function", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	write("package.json", read("package.json"))
	write("index.ts", "export default {{{\n")
	s.variables["folder"] = config.StringVariable(folder)

	text := func(filters string) string {
		return `
resource "metorial_custom_provider" "remote" {
  name   = "Remote ${var.run}"
  remote = { url = "${var.mcp_url}/${var.run}", protocol = "streamable_http" }
}

resource "metorial_custom_provider" "function" {
  name = "Function ${var.run}"
  function = {
    runtime     = { identifier = "nodejs", version = "24.x" }
    source_dir  = var.folder
    env         = { API_KEY = var.secret }
    env_version = 1
  }
}

resource "metorial_provider_auth_credentials" "app" {
  provider_id   = var.oauth_provider_slug
  auth_method   = "oauth"
  name          = "App ${var.run}"
  client_id     = "app"
  client_secret = var.secret
}

resource "metorial_provider" "oauth" {
  provider_id         = var.oauth_provider_slug
  auth_method         = "oauth"
  auth_credentials_id = metorial_provider_auth_credentials.app.id
  name                = "OAuth ${var.run}"
  ` + filters + `
}

resource "metorial_provider" "catalog" {
  provider_id = var.catalog_slug
  name        = "Catalog ${var.run}"
}

resource "metorial_provider" "remote" {
  provider_id = metorial_custom_provider.remote.provider_id
  name        = "Remote ${var.run}"
}

resource "metorial_provider" "function" {
  provider_id = metorial_custom_provider.function.provider_id
  name        = "Function ${var.run}"
}

resource "metorial_connector" "all" {
  name         = "All ${var.run}"
  provider_ids = [metorial_provider.oauth.id, metorial_provider.catalog.id, metorial_provider.remote.id, metorial_provider.function.id]
}

resource "metorial_connector" "one" {
  name         = "One ${var.run}"
  provider_ids = [metorial_provider.oauth.id]
}

resource "metorial_provider_auth_config" "first" {
  provider_id = var.oauth_provider_slug
  auth_method = "oauth"
  name        = "First ${var.run}"
  value       = { accessToken = var.secret }
}

resource "metorial_provider_auth_config" "second" {
  provider_id = var.oauth_provider_slug
  auth_method = "oauth"
  name        = "Second ${var.run}"
  value       = { accessToken = var.secret }
}
`
	}
	server := func(account string) string {
		return `
resource "metorial_magic_mcp_server" "a" {
  name           = "Terraform ${var.run}"
  connector_id   = metorial_connector.one.id
  auth_config_id = metorial_provider_auth_config.` + account + `.id
}
`
	}

	var integration, magic string
	versions := 0
	count := func(more int) func() {
		return func() {
			listed := s.call("GET", "/custom-provider-versions",
				url.Values{"custom_provider_id": {s.ids["metorial_custom_provider.function"]}, "limit": {"100"}}, nil)
			now := len(listed["items"].([]any))
			if versions > 0 && now != versions+more {
				t.Errorf("there were %d versions of the function and are now %d, but %d more were expected", versions, now, more)
			}
			versions = now
		}
	}
	kept := func() { s.same("the setup", &integration, s.ids["metorial_provider.oauth"]) }

	s.run(
		fails(s.step(text("")+server("first")), `(?s)deployment_failed.*log:.*TS1005`),
		before(s.step(text("")+server("first"), count(0), kept), func() { write("index.ts", read("index.ts")) }),
		s.step(text("")+server("first"), count(0), kept, func() { s.same("the server", &magic, s.ids["metorial_magic_mcp_server.a"]) }),
		updates(before(s.step(text(`tool_filters = [{ type = "tool_keys", keys = ["echo"] }]`)+server("second"), count(1), kept,
			func() { s.same("the server", &magic, s.ids["metorial_magic_mcp_server.a"]) }), func() {
			write("index.ts", strings.Replace(read("index.ts"), "Adds two numbers", "Adds two other numbers", 1))
		}), "metorial_custom_provider.function", "metorial_provider.oauth", "metorial_magic_mcp_server.a"),
	)
}

func TestAccScenarioSecondProvider(t *testing.T) {
	s := newScenario(t, "var.remote_provider var.other_provider")
	added := ""
	s.run(
		s.step(firstProvider),
		fails(before(s.step(firstProvider), func() {
			provider := os.Getenv("METORIAL_ACC_OTHER_PROVIDER")
			deployment := s.call("POST", "/provider-deployments", nil, map[string]any{"provider_id": provider, "name": "By hand"})
			added = s.call("POST", "/integration-providers", nil, map[string]any{
				"integration_id": s.ids["metorial_provider.first"], "provider_id": provider, "provider_deployment_id": deployment["id"],
			})["id"].(string)
		}), "This setup has no provider or more than one"),
		before(s.step(firstProvider), func() { s.call("DELETE", "/integration-providers/"+added, nil, nil) }),
	)
}
