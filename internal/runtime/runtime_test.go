package runtime_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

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

func testSpec(t *testing.T) *spec.Spec {
	t.Helper()
	data, err := os.ReadFile("testdata/spec.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := spec.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func factories(t *testing.T) map[string]func() (tfprotov6.ProviderServer, error) {
	custom := testSpec(t)
	return map[string]func() (tfprotov6.ProviderServer, error){
		"metorial": providerserver.NewProtocol6WithError(provider.NewForTest(custom, 10*time.Millisecond)),
	}
}

const apiKey = "metorial_sk_test_key"

func (api *fakeAPI) config(body string) string {
	return fmt.Sprintf("provider \"metorial\" {\n  api_key  = %q\n  api_host = %q\n}\n%s", apiKey, api.URL, body)
}

func thing(body string) string {
	return "resource \"metorial_thing\" \"a\" {\n  parent_id = \"par_1\"\n" + body + "\n}\n"
}

func run(t *testing.T, steps ...resource.TestStep) {
	t.Helper()
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories(t), Steps: steps})
}

// expectWrites compares the requests since the last check with `METHOD /path body`.
func expectWrites(t *testing.T, api *fakeAPI, wanted ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := []string{}
		for _, request := range api.writes() {
			got = append(got, strings.TrimSpace(request.method+" "+request.path+" "+request.raw))
		}
		if strings.Join(got, "\n") != strings.Join(wanted, "\n") {
			return fmt.Errorf("requests\n  got:\n%s\n  wanted:\n%s", strings.Join(got, "\n"), strings.Join(wanted, "\n"))
		}
		return nil
	}
}

func attr(name, value string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttr("metorial_thing.a", name, value)
}

func noAttr(name string) resource.TestCheckFunc {
	return resource.TestCheckNoResourceAttr("metorial_thing.a", name)
}

func action(address string, wanted plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, wanted)}}
}

const patchThing = "PATCH /parents/par_1/things/thg_1 "

const fullThing = `
  name        = "One"
  description = "First"
  note        = "Hello"
  level       = "high"
  size        = 3
  ratio       = 0.1
  enabled     = true
  tags        = ["x", "y", "z"]
  order       = ["b", "a"]
  metadata    = { team = "core" }
  data        = { list = [1, "two", true], inner = { deep = null, number = 1.5 } }
  region      = "eu"
  origin      = "import"
  address     = "https://one.example/a"
  sticky      = "yes"
  provider_id = "github"
  secret         = "s3cret-value"
  secret_version = 1
  settings    = { a = false }
  choice      = { type = "selected", ids = ["i1", "i2"] }
  filters     = [{ type = "tool_keys", keys = ["k"] }, { type = "tool_regex", pattern = "^get_" }]
  steps       = [{ limit = { count = 5 } }, { key = "mine", guard = { args = { repo = "acme/app" } } }]
  member_ids  = ["m1", "m2", "m3"]
  group_id    = "g1"
`

func TestEverythingAtOnce(t *testing.T) {
	api := newFakeAPI(t)
	run(t,
		resource.TestStep{
			Config: api.config(thing(fullThing)),
			Check: resource.ComposeAggregateTestCheckFunc(
				expectWrites(t, api,
					`POST /parents/par_1/things {"address":"https://one.example/a","choice":{"ids":["i1","i2"],"type":"selected"},`+
						`"config":{"secret":"s3cret-value","type":"secret"},"data":{"inner":{"number":1.5},"list":[1,"two",true]},`+
						`"description":"First","enabled":true,"filters":[{"keys":["k"],"type":"tool_keys"},{"pattern":"^get_","type":"tool_regex"}],`+
						`"kind":"thing","level":"high","metadata":{"team":"core"},"name":"One","note":"Hello","order":["b","a"],"origin":"import",`+
						`"provider_id":"github","ratio":0.1,"region":"eu","size":3,`+
						`"steps":[{"limit":{"count":5},"type":"limit"},{"guard":{"args":{"repo":"acme/app"}},"key":"mine","type":"guard"}],`+
						`"sticky":"yes","tags":["x","y","z"]}`,
					patchThing+`{"settings":{"a":false}}`,
					`POST /things/thg_1/members {"ids":["m1","m2","m3"]}`,
					`POST /things/thg_1/group {"group_id":"g1"}`,
				),
				attr("id", "thg_1"),
				attr("provider_id", "github"),
				attr("settings.a", "false"),
				attr("settings.b.0", "md"),
				attr("url", "https://things.example/thg_1"),
				attr("links.0.href", "https://a.example"),
				noAttr("secret"),
			),
		},
		// The framework already checks that a second plan is empty.
		resource.TestStep{
			ResourceName: "metorial_thing.a", ImportState: true, ImportStateId: "par_1/thg_1", ImportStateVerify: true,
			ImportStateVerifyIgnore: []string{"origin", "secret_version", "provider_id", "data", "steps", "note"},
		},
		resource.TestStep{
			Config:           api.config(thing(`name = "One"`)),
			ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionReplace),
		},
	)
}

func TestMinimalAndEmptyValues(t *testing.T) {
	api := newFakeAPI(t)
	run(t,
		resource.TestStep{
			Config: api.config(thing(`name = "One"`)),
			Check: resource.ComposeAggregateTestCheckFunc(
				expectWrites(t, api, `POST /parents/par_1/things {"enabled":false,"kind":"thing","name":"One","order":[]}`),
				noAttr("description"), noAttr("metadata.%"), noAttr("tags.#"), noAttr("choice.%"), noAttr("steps"),
				attr("level", "low"), attr("order.#", "0"), attr("member_ids.#", "0"),
			),
		},
		resource.TestStep{
			Config: api.config(thing("name = \"One\"\nmetadata = {}\ntags = []\nnote = \"\"")),
			Check:  resource.ComposeAggregateTestCheckFunc(attr("metadata.%", "0"), attr("tags.#", "0")),
		},
	)
}

func TestUpdates(t *testing.T) {
	cases := []struct{ name, before, after, request string }{
		{"text", `description = "a"`, `description = "b"`, `{"description":"b"}`},
		{"cleared text", `description = "a"`, ``, `{"description":null}`},
		{"cleared with another value", `note = "a"`, ``, `{"note":""}`},
		{"server value", `level = "high"`, `level = "low"`, `{"level":"low"}`},
		{"cleared number", `ratio = 1.25`, ``, `{"ratio":null}`},
		{"back to the default", `enabled = true`, ``, `{"enabled":false}`},
		{"cleared list with a default", `order = ["a"]`, ``, `{"order":[]}`},
		{"set", `tags = ["a", "b"]`, `tags = ["b", "c"]`, `{"tags":["b","c"]}`},
		{"cleared set", `tags = ["a"]`, ``, `{"tags":null}`},
		{"map", `metadata = { a = "1" }`, `metadata = { b = "2" }`, `{"metadata":{"b":"2"}}`},
		{"dynamic", `data = { a = [1] }`, `data = { a = [1, { b = "c" }] }`, `{"data":{"a":[1,{"b":"c"}]}}`},
		{"cleared dynamic", `data = { a = [1] }`, ``, `{"data":null}`},
		{"one key of an object", `settings = { a = false, b = ["x"] }`, `settings = { a = false, b = ["y"] }`, `{"settings":{"b":["y"]}}`},
		{"a whole object", `choice = { type = "selected", ids = ["a"] }`, `choice = { type = "selected", ids = ["a", "b"] }`,
			`{"choice":{"ids":["a","b"],"type":"selected"}}`},
		{"a cleared key of a whole object", `choice = { type = "selected", ids = ["a"] }`, `choice = { type = "selected" }`,
			`{"choice":{"type":"selected"}}`},
		{"a cleared object", `choice = { type = "selected", ids = ["a"] }`, ``, `{"choice":{"type":"all"}}`},
		{"list of objects", `filters = [{ type = "tool_keys", keys = ["a"] }]`, `filters = [{ type = "tool_keys", keys = ["b"] }]`,
			`{"filters":[{"keys":["b"],"type":"tool_keys"}]}`},
		{"cleared list of objects", `filters = [{ type = "tool_keys", keys = ["a"] }]`, ``, `{"filters":null}`},
		{"tagged objects", `steps = [{ limit = { count = 1 } }]`, `steps = [{ guard = {} }]`, `{"steps":[{"guard":{},"type":"guard"}]}`},
		{"a new secret", "secret = \"a\"\nsecret_version = 1", "secret = \"b\"\nsecret_version = 2",
			`{"config":{"secret":"b","type":"secret"}}`},
		{"a removed secret", "secret = \"a\"\nsecret_version = 1", "", `{"config":{"secret":null,"type":"secret"}}`},
		{"the same host", `address = "https://one.example/a"`, `address = "https://one.example/b"`, `{"address":"https://one.example/b"}`},
		{"another sticky value", `sticky = "a"`, `sticky = "b"`, `{"sticky":"b"}`},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t)
			run(t,
				resource.TestStep{
					Config: api.config(thing("name = \"One\"\n" + test.before)),
					Check:  func(*terraform.State) error { api.writes(); return nil },
				},
				resource.TestStep{
					Config:           api.config(thing("name = \"One\"\n" + test.after)),
					ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionUpdate),
					Check:            expectWrites(t, api, patchThing+test.request),
				},
			)
		})
	}
}

func TestNoChange(t *testing.T) {
	cases := map[string][2]string{
		"a removed server value stays":        {`level = "high"`, ``},
		"a secret without a new version":      {"secret = \"a\"\nsecret_version = 1", "secret = \"b\"\nsecret_version = 1"},
		"the same provider, by ID":            {`provider_id = "github"`, `provider_id = "pro_1"`},
		"another order of a set":              {`tags = ["a", "b"]`, `tags = ["b", "a"]`},
		"the same data with another type":     {`data = { a = ["x"] }`, `data = { a = tolist(["x"]) }`},
		"a default that is written out":       {``, `enabled = false`},
		"null and an empty object of the API": {``, `metadata = null`},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t)
			run(t,
				resource.TestStep{Config: api.config(thing("name = \"One\"\n" + test[0]))},
				resource.TestStep{
					Config:           api.config(thing("name = \"One\"\n" + test[1])),
					ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionNoop),
				},
			)
		})
	}
}

func TestReplaces(t *testing.T) {
	cases := map[string][2]string{
		"replace":             {`region = "eu"`, `region = "us"`},
		"replace when added":  {``, `region = "us"`},
		"replace, never read": {`origin = "a"`, `origin = "b"`},
		"another host":        {`address = "https://one.example"`, `address = "https://two.example"`},
		"removed":             {`sticky = "a"`, ``},
		"another provider":    {`provider_id = "github"`, `provider_id = "linear"`},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t)
			run(t,
				resource.TestStep{Config: api.config(thing("name = \"One\"\n" + test[0]))},
				resource.TestStep{
					Config:           api.config(thing("name = \"One\"\n" + test[1])),
					ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionReplace),
					Check:            attr("id", "thg_2"),
				},
			)
		})
	}
}

func TestMembersAndSwitches(t *testing.T) {
	api := newFakeAPI(t)
	run(t,
		resource.TestStep{
			Config: api.config(thing("name = \"One\"\nmember_ids = [\"m1\", \"m2\", \"m3\"]")),
			Check: expectWrites(t, api,
				`POST /parents/par_1/things {"enabled":false,"kind":"thing","name":"One","order":[]}`,
				`POST /things/thg_1/members {"ids":["m1","m2","m3"]}`),
		},
		resource.TestStep{
			Config: api.config(thing("name = \"One\"\nmember_ids = [\"m3\", \"m4\"]\ngroup_id = \"g1\"")),
			Check: expectWrites(t, api,
				`DELETE /things/thg_1/members {"ids":["m1","m2"]}`,
				`POST /things/thg_1/members {"ids":["m4"]}`,
				`POST /things/thg_1/group {"group_id":"g1"}`),
		},
		resource.TestStep{
			Config: api.config(thing("name = \"One\"\nmember_ids = [\"m3\", \"m4\", \"m5\"]")),
			Check: expectWrites(t, api,
				`POST /things/thg_1/members {"ids":["m5"]}`,
				`DELETE /things/thg_1/group`),
		},
		resource.TestStep{
			Config: api.config(thing("name = \"One\"")),
			Check:  expectWrites(t, api, `DELETE /things/thg_1/members {"ids":["m3","m4","m5"]}`),
		},
	)
}

func TestDrift(t *testing.T) {
	api := newFakeAPI(t)
	config := api.config(thing("name = \"One\"\ndescription = \"mine\""))
	run(t,
		resource.TestStep{Config: config},
		resource.TestStep{
			PreConfig: func() { api.change("thg_1", fields{"description": "theirs"}); api.writes() },
			Config:    config,
			Check:     expectWrites(t, api, patchThing+`{"description":"mine"}`),
		},
		// Something set in the dashboard that the config doesn't have.
		resource.TestStep{
			PreConfig: func() { api.change("thg_1", fields{"tags": []any{"theirs"}}); api.writes() },
			Config:    config,
			Check:     expectWrites(t, api, patchThing+`{"tags":null}`),
		},
		// Archived counts as deleted, and so does a 404.
		resource.TestStep{
			PreConfig:        func() { api.change("thg_1", fields{"status": "archived"}) },
			Config:           config,
			ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionCreate),
			Check:            attr("id", "thg_2"),
		},
		resource.TestStep{
			PreConfig: func() { api.mutex.Lock(); delete(api.records, "thg_2"); api.mutex.Unlock() },
			Config:    config,
			Check:     attr("id", "thg_3"),
		},
		resource.TestStep{
			PreConfig:   func() { api.change("thg_3", fields{"owner": nil}) },
			Config:      config,
			ExpectError: regexp.MustCompile("This thing has several owners"),
		},
		resource.TestStep{
			PreConfig: func() { api.change("thg_3", fields{"owner": fields{"id": "usr_1"}}) },
			Config:    config,
		},
	)
}

func TestImport(t *testing.T) {
	api := newFakeAPI(t)
	config := api.config(thing(fullThing))
	importBlock := "import {\n  to = metorial_thing.a\n  id = \"par_1/thg_1\"\n}\n"
	seed := func() {
		api.records["thg_1"] = fields{"id": "thg_1"}
		api.prepare("things", api.records["thg_1"], fields{
			"name": "One", "description": "First", "note": "Hello", "level": "high", "size": 3, "ratio": 0.1, "enabled": true,
			"tags": []any{"x", "y", "z"}, "order": []any{"b", "a"}, "metadata": fields{"team": "core"},
			"data":   fields{"list": []any{1, "two", true}, "inner": fields{"number": 1.5}},
			"region": "eu", "address": "https://one.example/a", "sticky": "yes", "provider_id": "github",
			"settings": fields{"a": false}, "choice": fields{"type": "selected", "ids": []any{"i1", "i2"}},
			"filters":  []any{fields{"type": "tool_keys", "keys": []any{"k"}}, fields{"type": "tool_regex", "pattern": "^get_"}},
			"steps":    []any{fields{"type": "limit", "limit": fields{"count": 5}}, fields{"type": "guard", "key": "mine", "guard": fields{"args": fields{"repo": "acme/app"}}}},
			"$members": []any{"m1", "m2", "m3"}, "group": fields{"id": "g1"},
		})
	}
	run(t,
		// What the API never returns (`origin`, the secret) is taken over in place. Nothing is replaced.
		resource.TestStep{
			PreConfig:        seed,
			Config:           config + importBlock,
			ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionUpdate),
			Check: resource.ComposeAggregateTestCheckFunc(
				attr("id", "thg_1"), attr("origin", "import"), attr("provider_id", "pro_1"), attr("secret_version", "1")),
		},
		resource.TestStep{Config: config, ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionNoop)},
		// After the first apply a change of it counts again.
		resource.TestStep{
			Config:           strings.Replace(config, `"import"`, `"other"`, 1),
			ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionReplace),
		},
		resource.TestStep{
			ResourceName: "metorial_thing.a", ImportState: true, ImportStateId: "thg_1",
			ExpectError: regexp.MustCompile(`<parent_id>/<id>`),
		},
	)
}

func TestImportWithDefaults(t *testing.T) {
	api := newFakeAPI(t)
	api.records["thg_1"] = fields{"id": "thg_1"}
	api.prepare("things", api.records["thg_1"], fields{"name": "One", "order": []any{}})
	run(t, resource.TestStep{
		Config:           api.config(thing(`name = "One"`) + "import {\n  to = metorial_thing.a\n  id = \"par_1/thg_1\"\n}\n"),
		ConfigPlanChecks: action("metorial_thing.a", plancheck.ResourceActionNoop),
	})
}

func fail(status int, body fields) func(w http.ResponseWriter) {
	return func(w http.ResponseWriter) { respond(w, status, body) }
}

func on(method, suffix string, answer func(w http.ResponseWriter)) func(http.ResponseWriter, sent) bool {
	return func(w http.ResponseWriter, request sent) bool {
		if request.method != method || !strings.HasSuffix(request.path, suffix) {
			return false
		}
		answer(w)
		return true
	}
}

func count(api *fakeAPI, method, suffix string) int {
	total := 0
	for _, request := range api.writes() {
		if request.method == method && strings.HasSuffix(request.path, suffix) {
			total++
		}
	}
	return total
}

func TestCreateIsNotRepeated(t *testing.T) {
	for name, answer := range map[string]func(w http.ResponseWriter){
		"after a 502": fail(502, fields{"message": "Bad gateway"}),
		"after a lost connection": func(w http.ResponseWriter) {
			connection, _, _ := w.(http.Hijacker).Hijack()
			connection.Close()
		},
	} {
		t.Run(name, func(t *testing.T) {
			api := newFakeAPI(t)
			api.setIntercept(on("POST", "/things", answer))
			run(t, resource.TestStep{
				Config:      api.config(thing(`name = "One"`)),
				ExpectError: regexp.MustCompile(`Creating metorial_thing Failed`),
			})
			if total := count(api, "POST", "/things"); total != 1 {
				t.Fatalf("sent %d times", total)
			}
		})
	}
}

func TestCreateIsRepeatedAfter429(t *testing.T) {
	api := newFakeAPI(t)
	left := 1
	api.setIntercept(func(w http.ResponseWriter, request sent) bool {
		if request.method != "POST" || left == 0 {
			return false
		}
		left--
		w.Header().Set("Retry-After", "0")
		respond(w, 429, fields{"message": "Slow down"})
		return true
	})
	run(t, resource.TestStep{Config: api.config(thing(`name = "One"`)), Check: attr("id", "thg_1")})
	if total := count(api, "POST", "/things"); total != 2 {
		t.Fatalf("sent %d times", total)
	}
}

// The SDK gives up after three 429s.
func TestManyRateLimits(t *testing.T) {
	api := newFakeAPI(t)
	left := 4
	api.setIntercept(func(w http.ResponseWriter, request sent) bool {
		if request.method != "POST" || left == 0 {
			return false
		}
		left--
		w.Header().Set("Retry-After", "-2")
		respond(w, 429, fields{"message": "Slow down"})
		return true
	})
	run(t, resource.TestStep{Config: api.config(thing(`name = "One"`)), Check: attr("id", "thg_1")})
	if total := count(api, "POST", "/things"); total != 5 {
		t.Fatalf("sent %d times", total)
	}
}

func TestEmptyRequiredItemsAndGroups(t *testing.T) {
	api := newFakeAPI(t)
	box := func(body string) string {
		return api.config("resource \"metorial_box\" \"a\" {\n" + body + "\n}\n")
	}
	run(t,
		resource.TestStep{
			Config: box(`
				value = {}
				group = "one"
				items = [{ name = "a", limits = [{ count = 1 }] }, { name = "b" }]`),
			Check: expectWrites(t, api,
				`POST /boxes {"group":"one","items":[{"limits":[{"count":1}],"name":"a"},{"limits":null,"name":"b"}],"teams":[],"value":{}}`),
		},
		resource.TestStep{
			ResourceName:    "metorial_box.a",
			ImportState:     true,
			ImportStateKind: resource.ImportBlockWithID,
		},
		resource.TestStep{
			Config: box(`
				value = {}
				group = "two"
				items = [{ name = "a" }, { name = "b" }]`),
			Check: expectWrites(t, api,
				`PATCH /boxes/box_1 {"items":[{"limits":null,"name":"a"},{"limits":null,"name":"b"}]}`,
				`POST /boxes/box_1/detach`,
				`POST /boxes/box_1/attach {"group":"two"}`),
		},
		resource.TestStep{
			Config: box(`
				value = { a = 1 }`),
			Check: expectWrites(t, api,
				`PATCH /boxes/box_1 {"items":null,"value":{"a":1}}`,
				`POST /boxes/box_1/detach`),
		},
	)
}

func TestTeams(t *testing.T) {
	api := newFakeAPI(t)
	box := func(body string) string {
		return api.config("resource \"metorial_box\" \"a\" {\nvalue = {}\n" + body + "\n}\n")
	}
	step := func(body string, wanted plancheck.ResourceActionType) resource.TestStep {
		return resource.TestStep{Config: box(body), ConfigPlanChecks: action("metorial_box.a", wanted)}
	}
	run(t,
		step(`teams = ["a"]`, plancheck.ResourceActionCreate),
		step(`teams = ["b"]`, plancheck.ResourceActionUpdate),
		step(`teams = []`, plancheck.ResourceActionReplace),
		step(`teams = ["a"]`, plancheck.ResourceActionUpdate),
		step(``, plancheck.ResourceActionReplace),
		step("owner = \"o\"\nteams = []", plancheck.ResourceActionReplace),
		resource.TestStep{
			Config:      box("owner = \"o\"\nteams = [\"a\"]"),
			ExpectError: regexp.MustCompile("(?s)Invalid Combination.*Only one of `owner`, `teams` can be set"),
		},
		step(`owner = "o"`, plancheck.ResourceActionNoop),
	)
}

func TestReadIsRepeated(t *testing.T) {
	api := newFakeAPI(t)
	left := 2
	api.setIntercept(func(w http.ResponseWriter, request sent) bool {
		if request.method != "GET" || left == 0 {
			return false
		}
		left--
		respond(w, 503, fields{"message": "Not now"})
		return true
	})
	run(t, resource.TestStep{Config: api.config(thing(`name = "One"`)), Check: attr("id", "thg_1")})
}

func TestFailedSecondCallOfCreate(t *testing.T) {
	api := newFakeAPI(t)
	config := api.config(thing("name = \"One\"\nmember_ids = [\"m1\"]"))
	api.setIntercept(on("POST", "/members", fail(500, fields{"message": "Members are broken"})))
	run(t,
		resource.TestStep{Config: config, ExpectError: regexp.MustCompile("Members are broken")},
		// The ID was in the state, so the half-made one is replaced and nothing is left behind.
		resource.TestStep{
			PreConfig: func() { api.setIntercept(nil); api.writes() },
			Config:    config,
			Check: resource.ComposeAggregateTestCheckFunc(attr("id", "thg_2"), func(*terraform.State) error {
				if len(api.records) != 1 {
					return fmt.Errorf("there are %d records", len(api.records))
				}
				return nil
			}),
		},
	)
}

func TestFailedUpdateKeepsWhatWasApplied(t *testing.T) {
	api := newFakeAPI(t)
	after := api.config(thing("name = \"Two\"\nsecret = \"b\"\nsecret_version = 2\nmember_ids = [\"m1\"]"))
	run(t,
		resource.TestStep{Config: api.config(thing("name = \"One\"\nsecret = \"a\"\nsecret_version = 1"))},
		resource.TestStep{
			PreConfig:   func() { api.setIntercept(on("POST", "/members", fail(500, fields{"message": "Members are broken"}))) },
			Config:      after,
			ExpectError: regexp.MustCompile("Members are broken"),
		},
		// The name and the secret were sent already, so only the members are left.
		resource.TestStep{
			PreConfig: func() { api.setIntercept(nil); api.writes() },
			Config:    after,
			Check:     expectWrites(t, api, `POST /things/thg_1/members {"ids":["m1"]}`),
		},
	)
}

func TestStaleReadAfterWrite(t *testing.T) {
	api := newFakeAPI(t)
	stale := 0
	var before fields
	api.setIntercept(func(w http.ResponseWriter, request sent) bool {
		if request.method == "PATCH" {
			before, stale = present(api.records["thg_1"]), 2
		}
		if request.method == "GET" && strings.HasSuffix(request.path, "/thg_1") && stale > 0 {
			stale--
			respond(w, 200, before)
			return true
		}
		return false
	})
	run(t,
		resource.TestStep{Config: api.config(thing(`name = "One"`))},
		resource.TestStep{Config: api.config(thing(`name = "Two"`)), Check: attr("name", "Two")},
	)
}

func TestAPIErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   fields
		wanted string
	}{
		{"a field", 400, fields{"code": "invalid_data", "message": "The provided data is invalid.", "errors": []any{
			fields{"path": []any{"description"}, "message": "Too long"}}},
			"(?s)with metorial_thing.a.*description = .*`description`: Too long"},
		{"a nested field", 400, fields{"code": "invalid_data", "message": "Invalid.", "errors": []any{
			fields{"path": []any{"filters", "1", "pattern"}, "message": "Not a pattern"}}},
			"`filters.1.pattern`: Not a pattern"},
		{"a secret", 400, fields{"code": "invalid_data", "message": "Invalid.", "errors": []any{
			fields{"path": []any{"config", "secret"}, "message": "s3cret-value is wrong"}}},
			"`secret`: The API doesn't accept this value"},
		{"an unknown field", 400, fields{"code": "invalid_data", "message": "Invalid.", "errors": []any{
			fields{"path": []any{"elsewhere"}, "message": "Is wrong"}}},
			"elsewhere: Is wrong"},
		{"a plan", 402, fields{"code": "payment_required", "message": "Please upgrade"}, `(?s)Please upgrade.*plan of this\s+organization`},
		{"a flag", 403, fields{"code": "forbidden", "message": "You are not entitled"}, `(?s)You are not entitled.*isn't\s+turned on`},
		{"a described 403", 403, fields{"code": "import_disabled", "message": "Not enabled", "description": "An admin can turn it on."},
			`(?s)An admin can turn it on\..*import_disabled`},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t)
			api.setIntercept(on("POST", "/things", fail(test.status, test.body)))
			run(t, resource.TestStep{
				Config: api.config(thing("name = \"One\"\ndescription = \"x\"\nsecret = \"s3cret-value\"\n" +
					`filters = [{ type = "tool_keys" }, { type = "tool_regex", pattern = "(" }]`)),
				ExpectError: regexp.MustCompile(test.wanted),
			})
		})
	}
}

func TestValidation(t *testing.T) {
	access := func(body string) string {
		return "resource \"metorial_access\" \"a\" {\n  parent_id = \"par_1\"\n" + body + "\n}\n"
	}
	program := func(body string) string {
		return "resource \"metorial_program\" \"a\" {\n  name = \"One\"\n" + body + "\n}\n"
	}
	cases := map[string][2]string{
		"enum":                      {thing("name = \"a\"\nlevel = \"middle\""), "has to be one of `low`, `high`"},
		"enum in a list":            {thing("name = \"a\"\nfilters = [{ type = \"x\" }]"), "filters.0.type"},
		"none of the groups":        {access(``), "None of them is set"},
		"two groups":                {access("skill_id = \"a\"\nmarket_id = \"b\""), "Set are `skill_id`, `market_id`"},
		"half a group":              {access(`plugin_id = "a"`), "Only `plugin_id` is set"},
		"only with another":         {access("market_id = \"a\"\npermission = \"read\""), "only allowed together with `skill_id`"},
		"inside an object":          {program(`function = { runtime = "node" }`), "`function.source_dir`, `function.repository`"},
		"two tags":                  {thing("name = \"a\"\nsteps = [{ limit = { count = 1 }, guard = {} }]"), "exactly one of `limit`, `guard`"},
		"unknown name, untyped":     {thing("name = \"a\"\nsteps = [{ limits = { count = 1 } }]"), "no argument `limits`"},
		"missing value, untyped":    {thing("name = \"a\"\nsteps = [{ limit = {} }]"), "`steps.0.limit.count` is required"},
		"wrong type, untyped":       {thing("name = \"a\"\nsteps = [{ limit = { count = \"many\" } }]"), "has to be a whole number"},
		"no folder":                 {program(`function = { runtime = "node", source_dir = "./nowhere" }`), "Unreadable Folder"},
		"data source with nothing":  {"data \"metorial_thing\" \"a\" {\n  parent_id = \"par_1\"\n}\n", "exactly one of `id`, `name`"},
		"data source with too much": {"data \"metorial_thing\" \"a\" {\n  parent_id = \"par_1\"\n  id = \"a\"\n  name = \"b\"\n}\n", "exactly one of `id`, `name`"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t)
			wanted := strings.ReplaceAll(regexp.QuoteMeta(test[1]), " ", `\s+`)
			run(t, resource.TestStep{Config: api.config(test[0]), PlanOnly: true, ExpectError: regexp.MustCompile(wanted)})
		})
	}
}

func TestUnknownValuesPassValidation(t *testing.T) {
	api := newFakeAPI(t)
	run(t, resource.TestStep{
		Config: api.config(thing(`name = "One"`) + `
resource "metorial_access" "a" {
  parent_id = metorial_thing.a.id
  skill_id  = metorial_thing.a.id
}
`),
		Check: resource.TestCheckResourceAttr("metorial_access.a", "skill_id", "thg_1"),
	})
}

func TestAccess(t *testing.T) {
	api := newFakeAPI(t)
	access := func(name, body string) string {
		return "resource \"metorial_access\" \"" + name + "\" {\n  parent_id = \"par_1\"\n" + body + "\n}\n"
	}
	plugin := access("a", "market_id = \"mar_1\"\nplugin_id = \"plu_1\"")
	run(t,
		// The response has only the plugin. The marketplace stays as it is in the state.
		resource.TestStep{
			Config: api.config(plugin),
			Check: resource.ComposeAggregateTestCheckFunc(
				expectWrites(t, api, `POST /parents/par_1/access {"target":{"market_id":"mar_1","plugin_id":"plu_1","type":"plugin"}}`),
				resource.TestCheckResourceAttr("metorial_access.a", "market_id", "mar_1")),
		},
		resource.TestStep{
			Config: api.config(plugin + access("b", "market_id = \"mar_1\"\nplugin_id = \"plu_1\"")),
			ExpectError: regexp.MustCompile(
				`(?s)metorial_access Exists Already.*terraform import metorial_access\.<name> par_1/acc_1.*tofu import metorial_access\.<name>\s+par_1/acc_1`),
		},
		resource.TestStep{
			Config: api.config(access("a", "skill_id = \"skl_1\"\npermission = \"write\"")),
			Check:  resource.TestCheckResourceAttr("metorial_access.a", "id", "acc_2"),
		},
		resource.TestStep{
			PreConfig:        func() { api.writes() },
			Config:           api.config(access("a", "skill_id = \"skl_1\"\npermission = \"read\"")),
			ConfigPlanChecks: action("metorial_access.a", plancheck.ResourceActionUpdate),
			Check:            expectWrites(t, api, `PATCH /parents/par_1/access/acc_2 {"permission":"read"}`),
		},
	)
}

// The API made it for something else, and creating takes it over.
func TestUniqueWithException(t *testing.T) {
	api := newFakeAPI(t)
	api.records["acc_1"] = fields{"id": "acc_1", "via": "implied", "target": fields{"type": "skill", "skill": fields{"id": "skl_1"}}, "permission": "read"}
	api.order = append(api.order, "acc_1")
	config := api.config("resource \"metorial_access\" \"a\" {\n  parent_id = \"par_1\"\n  skill_id = \"skl_1\"\n}\n")
	run(t,
		resource.TestStep{Config: config, Check: resource.TestCheckResourceAttrSet("metorial_access.a", "id")},
		resource.TestStep{
			PreConfig: func() {
				api.mutex.Lock()
				defer api.mutex.Unlock()
				api.records["acc_1"]["via"] = "share"
			},
			Config:      config + "resource \"metorial_access\" \"b\" {\n  parent_id = \"par_1\"\n  skill_id = \"skl_1\"\n}\n",
			ExpectError: regexp.MustCompile("Exists Already"),
		},
	)
}

func TestImportOfUnreadValue(t *testing.T) {
	api := newFakeAPI(t)
	api.records["acc_1"] = fields{"id": "acc_1", "target": fields{"type": "plugin", "plugin": fields{"id": "plu_1"}}, "permission": "read"}
	run(t, resource.TestStep{
		Config: api.config("resource \"metorial_access\" \"a\" {\n  parent_id = \"par_1\"\n  market_id = \"mar_1\"\n  plugin_id = \"plu_1\"\n}\n" +
			"import {\n  to = metorial_access.a\n  id = \"par_1/acc_1\"\n}\n"),
		ConfigPlanChecks: action("metorial_access.a", plancheck.ResourceActionUpdate),
		Check: resource.ComposeAggregateTestCheckFunc(
			expectWrites(t, api),
			resource.TestCheckResourceAttr("metorial_access.a", "id", "acc_1")),
	})
}

func write(t *testing.T, folder, name, content string) {
	t.Helper()
	path := filepath.Join(folder, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestProgram(t *testing.T) {
	api := newFakeAPI(t)
	folder := t.TempDir()
	write(t, folder, "index.js", "one")
	write(t, folder, "lib/data.bin", "\xff\xfe")
	write(t, folder, ".env.local", "KEY=1")
	write(t, folder, "node_modules/a/index.js", "no")

	program := func(name, body string) string {
		return api.config(fmt.Sprintf("resource \"metorial_program\" \"a\" {\n  name = %q\n%s\n}\n", name, body))
	}
	function := func(version int) string {
		return fmt.Sprintf("function = {\n  runtime = \"node\"\n  source_dir = %q\n  env = { KEY = \"env-secret\" }\n  env_version = %d\n}", folder, version)
	}
	from := func(code string) string {
		return `"from":{"env":{"KEY":"env-secret"},"files":[{"content":"` + code + `","encoding":"utf-8","filename":"index.js"},` +
			`{"content":"//4=","encoding":"base64","filename":"lib/data.bin"}],"runtime":"node","type":"function"}`
	}
	config := program("One", function(1))

	run(t,
		resource.TestStep{
			Config: config,
			Check: resource.ComposeAggregateTestCheckFunc(
				expectWrites(t, api, `POST /programs {`+from("one")+`,"name":"One"}`),
				resource.TestCheckResourceAttr("metorial_program.a", "provider_id", "pro_of_prg_1")),
		},
		resource.TestStep{
			PreConfig: func() { write(t, folder, "index.js", "two"); write(t, folder, "node_modules/b.js", "x") },
			Config:    config,
			Check:     expectWrites(t, api, `POST /versions {`+from("two")+`,"program_id":"prg_1"}`),
		},
		resource.TestStep{
			Config: program("Two", function(1)),
			Check:  expectWrites(t, api, `PATCH /programs/prg_1 {"name":"Two"}`),
		},
		// The build fails: the error has its log, and the next apply tries again.
		resource.TestStep{
			PreConfig:   func() { write(t, folder, "index.js", "bad"); api.build = "failed" },
			Config:      program("Two", function(1)),
			ExpectError: regexp.MustCompile("(?s)ended with the status `failed`.*installed.*syntax error in index.js"),
		},
		resource.TestStep{
			PreConfig: func() { api.build = "ready"; api.writes() },
			Config:    program("Two", function(1)),
			Check:     expectWrites(t, api, `POST /versions {`+from("bad")+`,"program_id":"prg_1"}`),
		},
		resource.TestStep{
			Config: program("Two", function(2)),
			Check:  expectWrites(t, api, `POST /versions {`+from("bad")+`,"program_id":"prg_1"}`),
		},
		resource.TestStep{
			Config:           program("Two", `remote = { url = "https://one.example/mcp" }`),
			ConfigPlanChecks: action("metorial_program.a", plancheck.ResourceActionReplace),
		},
		resource.TestStep{
			PreConfig:        func() { api.writes() },
			Config:           program("Two", `remote = { url = "https://one.example/other" }`),
			ConfigPlanChecks: action("metorial_program.a", plancheck.ResourceActionUpdate),
			Check:            expectWrites(t, api, `POST /versions {"from":{"type":"remote","url":"https://one.example/other"},"program_id":"prg_2"}`),
		},
		// The API returns the new address although its build failed. The state must not believe it.
		resource.TestStep{
			PreConfig:   func() { api.build = "failed" },
			Config:      program("Two", `remote = { url = "https://one.example/third" }`),
			ExpectError: regexp.MustCompile("ended with the status `failed`"),
		},
		resource.TestStep{
			PreConfig: func() { api.build = "ready"; api.writes() },
			Config:    program("Two", `remote = { url = "https://one.example/third" }`),
			Check:     expectWrites(t, api, `POST /versions {"from":{"type":"remote","url":"https://one.example/third"},"program_id":"prg_2"}`),
		},
		resource.TestStep{
			Config:           program("Two", `remote = { url = "https://two.example/third" }`),
			ConfigPlanChecks: action("metorial_program.a", plancheck.ResourceActionReplace),
		},
	)
}

func TestFailedFirstBuild(t *testing.T) {
	api := newFakeAPI(t)
	api.build = "failed"
	config := api.config("resource \"metorial_program\" \"a\" {\n  name = \"One\"\n  remote = { url = \"https://one.example\" }\n}\n")
	run(t,
		resource.TestStep{Config: config, ExpectError: regexp.MustCompile("(?s)ended with the status `failed`.*syntax error")},
		resource.TestStep{
			PreConfig: func() { api.build = "ready" },
			Config:    config,
			Check:     resource.TestCheckResourceAttr("metorial_program.a", "id", "prg_2"),
		},
	)
	if len(api.records) != 0 {
		t.Fatalf("%d records are left", len(api.records))
	}
}

func TestPart(t *testing.T) {
	api := newFakeAPI(t)
	hub := func(name, body string) string {
		return api.config(fmt.Sprintf("resource \"metorial_hub\" \"a\" {\n  name = %q\n%s\n}\n", name, body) + `
resource "metorial_access" "a" {
  parent_id = "par_1"
  skill_id  = lookup(metorial_hub.a.audience_ids, "eng", "none")
}
`)
	}
	flow := `flow = { audiences = [{ key = "eng", when = { role = ["a"] } }, { key = "sales" }] }`
	flowBody := `{"config":{"audiences":[{"key":"eng","when":{"role":["a"]}},{"key":"sales"}]}}`
	check := func(name, value string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttr("metorial_hub.a", name, value)
	}

	run(t,
		// Without the part it isn't managed.
		resource.TestStep{Config: hub("One", ""), Check: check("audience_ids.%", "0")},
		resource.TestStep{
			PreConfig: func() {
				api.change("hub_1", fields{"$flow": fields{"version": fields{"status": "ready"}, "audience_ids": fields{"theirs": "aud_theirs"}, "config": fields{"strict": true}}})
				api.writes()
			},
			Config: hub("One", ""),
			Check: resource.ComposeAggregateTestCheckFunc(expectWrites(t, api), check("audience_ids.theirs", "aud_theirs"),
				resource.TestCheckNoResourceAttr("metorial_hub.a", "flow.strict")),
		},
		resource.TestStep{
			Config: hub("One", flow),
			Check: resource.ComposeAggregateTestCheckFunc(check("audience_ids.eng", "aud_eng"),
				resource.TestCheckResourceAttr("metorial_access.a", "skill_id", "aud_eng")),
		},
		// Another attribute changes: the IDs of the audiences stay known, so the grant isn't touched.
		resource.TestStep{
			PreConfig: func() { api.writes() },
			Config:    hub("Two", flow),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("metorial_hub.a", plancheck.ResourceActionUpdate),
				plancheck.ExpectResourceAction("metorial_access.a", plancheck.ResourceActionNoop),
			}},
			Check: expectWrites(t, api, `PATCH /hubs/hub_1 {"name":"Two"}`),
		},
		// `after`: the part is set again.
		resource.TestStep{
			Config: hub("Two", "provider_ids = [\"int_1\"]\n"+flow),
			Check: func(*terraform.State) error {
				got := []string{}
				for _, request := range api.writes() {
					if strings.HasPrefix(request.path, "/hubs") {
						got = append(got, request.method+" "+request.path+" "+request.raw)
					}
				}
				wanted := "PATCH /hubs/hub_1 {\"provider_ids\":[\"int_1\"]}\nPUT /hubs/hub_1/flow " + flowBody
				if strings.Join(got, "\n") != wanted {
					return fmt.Errorf("got %s", strings.Join(got, "\n"))
				}
				return nil
			},
		},
		resource.TestStep{
			Config: hub("Two", "provider_ids = [\"int_1\"]\nflow = { audiences = [{ key = \"eng\" }], adopt = [\"sales\"] }"),
			Check: func(*terraform.State) error {
				for _, request := range api.writes() {
					if request.method == "PUT" && strings.Contains(request.raw, `"adopt":["sales"]`) {
						return nil
					}
				}
				return fmt.Errorf("the audience is missing")
			},
		},
		// Removed: Terraform lets go of it, but it stays.
		resource.TestStep{
			Config: hub("Two", "provider_ids = [\"int_1\"]"),
			Check: resource.ComposeAggregateTestCheckFunc(expectWrites(t, api), check("audience_ids.eng", "aud_eng"),
				resource.TestCheckNoResourceAttr("metorial_hub.a", "flow.audiences")),
		},
	)
}

func TestPartKeys(t *testing.T) {
	api := newFakeAPI(t)
	config := func(keys ...string) string {
		audiences := []string{}
		for _, key := range keys {
			audiences = append(audiences, fmt.Sprintf("{ key = %q }", key))
		}
		result := "resource \"metorial_hub\" \"a\" {\n  name = \"One\"\n  flow = { audiences = [" + strings.Join(audiences, ", ") + "] }\n}\n"
		for _, key := range keys {
			result += fmt.Sprintf("resource \"metorial_access\" %q {\n  parent_id = \"par_1\"\n  skill_id = metorial_hub.a.audience_ids[%q]\n}\n", key, key)
		}
		return api.config(result)
	}
	skill := func(name, value string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttr("metorial_access."+name, "skill_id", value)
	}
	ids := tfpath("audience_ids")
	plan := func(wanted map[string]plancheck.ResourceActionType, more ...plancheck.PlanCheck) resource.ConfigPlanChecks {
		checks := append(more, plancheck.ExpectResourceAction("metorial_hub.a", plancheck.ResourceActionUpdate))
		for name, action := range wanted {
			checks = append(checks, plancheck.ExpectResourceAction("metorial_access."+name, action))
		}
		return resource.ConfigPlanChecks{PreApply: checks}
	}
	const noop, create, destroy = plancheck.ResourceActionNoop, plancheck.ResourceActionCreate, plancheck.ResourceActionDestroy

	run(t,
		// Also when it is created, the keys are known.
		resource.TestStep{
			Config:           config("eng", "sales"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectUnknownValue("metorial_hub.a", ids.AtMapKey("eng"))}},
			Check:            resource.ComposeAggregateTestCheckFunc(skill("eng", "aud_eng"), skill("sales", "aud_sales")),
		},
		// A new key is unknown, the other grants aren't touched.
		resource.TestStep{
			Config: config("ops", "eng", "sales"),
			ConfigPlanChecks: plan(map[string]plancheck.ResourceActionType{
				"eng": noop, "sales": noop, "ops": create}, plancheck.ExpectUnknownValue("metorial_hub.a", ids.AtMapKey("ops")),
				plancheck.ExpectKnownValue("metorial_hub.a", ids.AtMapKey("eng"), knownvalue.StringExact("aud_eng"))),
			Check: resource.ComposeAggregateTestCheckFunc(skill("eng", "aud_eng"), skill("ops", "aud_ops")),
		},
		resource.TestStep{
			Config: config("ops", "sales"),
			ConfigPlanChecks: plan(map[string]plancheck.ResourceActionType{
				"ops": noop, "sales": noop, "eng": destroy}),
			Check: resource.TestCheckNoResourceAttr("metorial_hub.a", "audience_ids.eng"),
		},
	)
}

func TestPartReadsBackDifferently(t *testing.T) {
	api := newFakeAPI(t)
	api.serverDefaults = true
	config := func(name, flow string) string {
		return api.config(fmt.Sprintf("resource \"metorial_hub\" \"a\" {\n  name = %q\n  flow = { %s }\n}\n", name, flow))
	}
	one, two := `audiences = [{ key = "eng", strategy = "all" }]`, `audiences = [{ key = "eng", strategy = "any" }]`
	stored := resource.TestCheckResourceAttr("metorial_hub.a", "flow.audiences.0.strategy", "all")

	run(t,
		// The test plans again after each step, so what the API adds isn't a change.
		resource.TestStep{Config: config("One", one), Check: resource.ComposeAggregateTestCheckFunc(stored,
			resource.TestCheckNoResourceAttr("metorial_hub.a", "flow.audiences.0.when_exceeded"))},
		resource.TestStep{Config: config("Two", one), Check: stored},
		// The version fails: the state keeps the old one, although the config of the API doesn't tell.
		resource.TestStep{
			PreConfig:   func() { api.flowStatus = "failed" },
			Config:      config("Two", two),
			ExpectError: regexp.MustCompile("(?s)ended with the status `failed`.*The code doesn't build."),
		},
		resource.TestStep{
			PreConfig:        func() { api.flowStatus = "" },
			Config:           config("Two", two),
			ConfigPlanChecks: action("metorial_hub.a", plancheck.ResourceActionUpdate),
			Check:            resource.TestCheckResourceAttr("metorial_hub.a", "flow.audiences.0.strategy", "any"),
		},
		// Somebody else changes it.
		resource.TestStep{
			PreConfig: func() {
				api.change("hub_1", fields{"$flow": fields{"version": fields{"status": "ready"}, "audience_ids": fields{"eng": "aud_eng"},
					"config": fields{"audiences": []any{fields{"key": "eng", "strategy": "all", "when_exceeded": "reject"}}}}})
			},
			Config:           config("Two", two),
			ConfigPlanChecks: action("metorial_hub.a", plancheck.ResourceActionUpdate),
			Check:            resource.TestCheckResourceAttr("metorial_hub.a", "flow.audiences.0.strategy", "any"),
		},
	)
}

func TestPartWithMapAndJSON(t *testing.T) {
	api := newFakeAPI(t)
	config := func(overrides string) string {
		return api.config("resource \"metorial_hub\" \"a\" {\n  name = \"One\"\n  flow = { overrides = " + overrides + " }\n}\n")
	}
	sent := func(wanted string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			for _, request := range api.writes() {
				if request.method == "PUT" && strings.HasPrefix(request.raw, `{"config":{"overrides":`+wanted+`}`) {
					return nil
				}
			}
			return fmt.Errorf("%s wasn't sent", wanted)
		}
	}
	run(t,
		resource.TestStep{
			Config: config(`{ "a-tool" = { name = "x", args = jsonencode({ z = 1.50, a = ["b", null] }) }, other = { args = jsonencode("text") } }`),
			Check:  sent(`{"a-tool":{"args":{"a":["b",null],"z":1.5},"name":"x"},"other":{"args":"text"}}`),
		},
		// Only the form of the JSON is different.
		resource.TestStep{
			Config:   config(`{ "a-tool" = { name = "x", args = "{ \"z\": 1.5,  \"a\": [\"b\", null] }" }, other = { args = "\"text\"" } }`),
			PlanOnly: true,
		},
		resource.TestStep{Config: config(`{ "a-tool" = { args = "text" } }`), ExpectError: regexp.MustCompile("Invalid JSON")},
		resource.TestStep{
			Config: config(`{ "a-tool" = { name = "x", args = "false" } }`),
			Check:  sent(`{"a-tool":{"args":false,"name":"x"}}`),
		},
		// Drift comes back as the API has it.
		resource.TestStep{
			PreConfig: func() {
				api.change("hub_1", fields{"$flow": fields{"version": fields{"status": "ready"}, "audience_ids": fields{},
					"config": fields{"overrides": fields{"b": fields{"args": fields{"k": "v"}}}}}})
			},
			RefreshState:       true,
			ExpectNonEmptyPlan: true,
			Check:              resource.TestCheckResourceAttr("metorial_hub.a", "flow.overrides.b.args", `{"k":"v"}`),
		},
	)
}

func TestPartConfirmsOnlyWhatThePlanShowed(t *testing.T) {
	api := newFakeAPI(t)
	config := func(extra, flow string) string {
		return api.config(extra + "resource \"metorial_hub\" \"a\" {\n  name = \"One\"\n  flow = { " + flow + " }\n}\n")
	}
	confirmed := func(wanted bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			for _, request := range api.writes() {
				if request.method == "PUT" && request.body["confirm_breaking"] == true != wanted {
					return fmt.Errorf("sent %s", request.raw)
				}
			}
			return nil
		}
	}
	later := "resource \"metorial_hub\" \"b\" {\n  name = \"Other\"\n}\n"
	unknownKey := `strict = true, audiences = [{ key = metorial_hub.b.id }]`

	run(t,
		resource.TestStep{Config: config("", `audiences = [{ key = "a" }]`), Check: confirmed(true)},
		resource.TestStep{Config: config("", `strict = true`), Check: confirmed(true)},
		resource.TestStep{Config: config("", `audiences = [{ key = "a" }]`), Check: confirmed(false)},
		resource.TestStep{Config: config(later, unknownKey), ExpectError: regexp.MustCompile("(?s)Not Applied Yet.*Run it again")},
		resource.TestStep{
			PreConfig: func() {
				for _, request := range api.writes() {
					if request.method == "PUT" {
						t.Errorf("it was set although nobody saw that it is breaking: %s", request.raw)
					}
				}
			},
			Config: config(later, unknownKey), Check: confirmed(true),
		},
	)
}

// Nobody uses what was just made, and there is no plan that could show what its part takes away.
func TestPartOfNewResourceIsConfirmed(t *testing.T) {
	api := newFakeAPI(t)
	run(t, resource.TestStep{
		Config: api.config("resource \"metorial_hub\" \"a\" {\n  name = \"One\"\n  flow = { strict = true }\n}\n"),
	})
}

func TestFirstPartWithSomethingNew(t *testing.T) {
	api := newFakeAPI(t)
	config := func(providers, flow string) string {
		return api.config("resource \"metorial_hub\" \"a\" {\n  name = \"One\"\n  provider_ids = [" + providers + "]\n" + flow + "\n}\n")
	}
	run(t,
		resource.TestStep{Config: config(`"int_1"`, "")},
		resource.TestStep{
			Config:      config(`"int_1", "int_2"`, "flow = {}"),
			ExpectError: regexp.MustCompile("(?s)First `flow` Together With New `provider_ids`"),
		},
		resource.TestStep{Config: config(`"int_1"`, "flow = {}")},
		resource.TestStep{Config: config(`"int_1", "int_2"`, "flow = {}")},
	)
}

func TestImportReadsPart(t *testing.T) {
	api := newFakeAPI(t)
	api.records["hub_1"] = fields{"id": "hub_1", "name": "One", "provider_ids": []any{},
		"$flow": fields{"version": fields{"status": "ready"}, "audience_ids": fields{"eng": "aud_eng"}, "config": fields{"strict": true}}}
	run(t, resource.TestStep{
		Config: api.config("resource \"metorial_hub\" \"a\" {\n  name = \"One\"\n  flow = { strict = true }\n}\n" +
			"import {\n  to = metorial_hub.a\n  id = \"hub_1\"\n}\n"),
		ConfigPlanChecks: action("metorial_hub.a", plancheck.ResourceActionNoop),
	})
}

func TestDataSource(t *testing.T) {
	api := newFakeAPI(t)
	for i, name := range []string{"One", "Two", "Three", "Four", "Four"} {
		id := fmt.Sprintf("thg_%d", i+1)
		api.records[id] = fields{"id": id}
		api.prepare("things", api.records[id], fields{"name": name, "tags": []any{"t"}})
		api.order = append(api.order, id)
	}
	data := func(body string) string {
		return api.config("data \"metorial_thing\" \"a\" {\n  parent_id = \"par_1\"\n  " + body + "\n}\n")
	}
	check := func(name, value string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttr("data.metorial_thing.a", name, value)
	}
	run(t,
		resource.TestStep{Config: data(`id = "thg_2"`), Check: resource.ComposeAggregateTestCheckFunc(check("name", "Two"), check("tags.0", "t"))},
		resource.TestStep{Config: data(`name = "Three"`), Check: check("id", "thg_3")},
		resource.TestStep{Config: data(`name = "Four"`), ExpectError: regexp.MustCompile("(?s)There are 2.*thg_4, thg_5")},
		resource.TestStep{Config: data(`name = "three"`), ExpectError: regexp.MustCompile("Not Found")},
		resource.TestStep{Config: data(`id = "thg_9"`), ExpectError: regexp.MustCompile("Not Found")},
		resource.TestStep{
			PreConfig:   func() { api.change("thg_3", fields{"status": "archived"}) },
			Config:      data(`name = "Three"`),
			ExpectError: regexp.MustCompile("Not Found"),
		},
	)
}

func TestHeaders(t *testing.T) {
	api := newFakeAPI(t)
	run(t, resource.TestStep{
		Config: fmt.Sprintf("provider \"metorial\" {\n  api_key = %q\n  api_host = \"%s/\"\n  instance_id = \"ins_1\"\n}\n", apiKey, api.URL) + thing(`name = "One"`),
		Check: func(*terraform.State) error {
			header := api.writes()[0].header
			for name, value := range map[string]string{
				"Authorization": "Bearer " + apiKey, "Metorial-Instance-Id": "ins_1", "Metorial-Version": "test_version",
				"User-Agent": "terraform-provider-metorial/test",
			} {
				if header.Get(name) != value {
					return fmt.Errorf("%s is %q", name, header.Get(name))
				}
			}
			return nil
		},
	})
}

func TestMissingKey(t *testing.T) {
	t.Setenv("METORIAL_API_KEY", "")
	run(t, resource.TestStep{
		Config: "provider \"metorial\" {}\n" + thing(`name = "One"`), ExpectError: regexp.MustCompile("Missing API Key"),
	})
}

func TestSecretsAreNotInTheState(t *testing.T) {
	api := newFakeAPI(t)
	run(t, resource.TestStep{
		Config: api.config(thing(fullThing)),
		ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
			plancheck.ExpectSensitiveValue("metorial_thing.a", tfpath("token")),
		}},
		Check: func(state *terraform.State) error {
			data, _ := json.Marshal(state)
			if strings.Contains(string(data), "s3cret-value") {
				return fmt.Errorf("the secret is in the state")
			}
			return nil
		},
	})
}
