package runtime_test

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func tfpath(name string) tfjsonpath.Path { return tfjsonpath.New(name) }

// workspace runs the real command line with a provider built from testdata/provider.
type workspace struct {
	t      *testing.T
	folder string
	env    []string
}

func newWorkspace(t *testing.T, config string) *workspace {
	t.Helper()
	folder := t.TempDir()

	binary := filepath.Join(folder, "bin", "terraform-provider-metorial")
	build := exec.Command("go", "build", "-o", binary, "./testdata/provider")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%s: %s", err, output)
	}

	write(t, folder, "cli.tfrc", "provider_installation {\n  dev_overrides { \"metorial/metorial\" = \""+
		filepath.Dir(binary)+"\" }\n  direct {}\n}\n")
	write(t, folder, "main.tf", "terraform {\n  required_providers {\n    metorial = { source = \"metorial/metorial\" }\n  }\n}\n"+config)

	custom, err := filepath.Abs("testdata/spec.json")
	if err != nil {
		t.Fatal(err)
	}
	return &workspace{t: t, folder: folder, env: append(os.Environ(),
		"TF_CLI_CONFIG_FILE="+filepath.Join(folder, "cli.tfrc"), "TF_IN_AUTOMATION=1", "TEST_SPEC="+custom, "TF_LOG=")}
}

func (w *workspace) run(arguments ...string) string {
	w.t.Helper()
	command := exec.Command(os.Getenv("TF_ACC_TERRAFORM_PATH"), arguments...)
	command.Dir, command.Env = w.folder, w.env
	output, err := command.CombinedOutput()
	if err != nil {
		w.t.Fatalf("%v: %s\n%s", arguments, err, output)
	}
	return string(output)
}

// failedPlan returns the output of a plan that has to fail, on one line.
func (w *workspace) failedPlan(config string) string {
	w.t.Helper()
	write(w.t, w.folder, "main.tf", config)
	command := exec.Command(os.Getenv("TF_ACC_TERRAFORM_PATH"), "plan", "-no-color")
	command.Dir, command.Env = w.folder, w.env
	output, err := command.CombinedOutput()
	if err == nil {
		w.t.Fatalf("the plan should fail:\n%s", output)
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(string(output), "│", " ")), " ")
}

func (w *workspace) read(name string) string {
	w.t.Helper()
	data, err := os.ReadFile(filepath.Join(w.folder, name))
	if err != nil {
		w.t.Fatal(err)
	}
	return string(data)
}

// unzip returns everything in a plan file as one text.
func (w *workspace) unzip(name string) string {
	w.t.Helper()
	data := []byte(w.read(name))
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		w.t.Fatal(err)
	}
	result := strings.Builder{}
	for _, file := range archive.File {
		content, err := file.Open()
		if err != nil {
			w.t.Fatal(err)
		}
		_, _ = io.Copy(&result, content)
		content.Close()
	}
	return result.String()
}

// The secrets come from ephemeral variables, as the docs recommend.
func TestSecretsAreNotInFiles(t *testing.T) {
	if os.Getenv("TF_ACC_TERRAFORM_PATH") == "" {
		t.Skip("needs terraform or tofu")
	}
	api := newFakeAPI(t)
	source := t.TempDir()
	write(t, source, "index.js", "one")

	config := func(version string) string {
		return `
variable "secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

provider "metorial" {}

resource "metorial_thing" "a" {
  parent_id      = "par_1"
  name           = "One"
  secret         = "text-${var.secret}"
  secret_version = ` + version + `
}

resource "metorial_account" "a" {
  name          = "One"
  value         = { nested = { token = "dynamic-${var.secret}" } }
  value_version = ` + version + `
}

resource "metorial_program" "a" {
  name = "One"
  function = {
    runtime     = "node"
    source_dir  = "` + source + `"
    env         = { KEY = "env-${var.secret}" }
    env_version = ` + version + `
  }
}
`
	}

	w := newWorkspace(t, config("1"))
	w.env = append(w.env, "METORIAL_API_KEY="+apiKey, "METORIAL_API_HOST="+api.URL, "TF_VAR_secret=hunter2")
	check := func() {
		t.Helper()
		for name, content := range map[string]string{
			"the plan": w.unzip("plan"), "the plan as JSON": w.run("show", "-json", "plan"), "the state": w.read("terraform.tfstate"),
		} {
			for _, secret := range []string{"hunter2", apiKey} {
				if strings.Contains(content, secret) {
					t.Errorf("%s has %s", name, secret)
				}
			}
		}
	}
	received := func(wanted ...string) {
		t.Helper()
		all := ""
		for _, request := range api.writes() {
			all += request.raw
		}
		for _, secret := range wanted {
			if !strings.Contains(all, secret) {
				t.Errorf("the API didn't get %s", secret)
			}
		}
	}

	w.run("plan", "-out=plan")
	w.run("apply", "plan")
	check()
	received("text-hunter2", "dynamic-hunter2", "env-hunter2")

	w.env = append(w.env, "TF_VAR_secret=hunter2-new")
	main := strings.Split(w.read("main.tf"), "\nvariable")[0]
	write(t, w.folder, "main.tf", main+config("2"))
	w.run("plan", "-out=plan")
	w.run("apply", "plan")
	check()
	received("text-hunter2-new", "dynamic-hunter2-new", "env-hunter2-new")
}

func TestWarnings(t *testing.T) {
	if os.Getenv("TF_ACC_TERRAFORM_PATH") == "" {
		t.Skip("needs terraform or tofu")
	}
	api := newFakeAPI(t)
	api.settings["allow_import"] = false

	w := newWorkspace(t, "")
	w.env = append(w.env, "METORIAL_API_KEY="+apiKey, "METORIAL_API_HOST="+api.URL)
	main := w.read("main.tf")
	plan := func(config string, wanted ...string) {
		t.Helper()
		write(t, w.folder, "main.tf", main+config)
		output := strings.Join(strings.Fields(strings.ReplaceAll(w.run("plan", "-no-color", "-out=plan"), "│", " ")), " ")
		for _, text := range wanted {
			if !strings.Contains(output, text) {
				t.Errorf("the plan doesn't say %q:\n%s", text, output)
			}
		}
	}

	hub := func(flow string) string {
		return "resource \"metorial_hub\" \"a\" {\n  name = \"One\"\n" + flow + "\n}\n"
	}
	account := "resource \"metorial_account\" \"a\" {\n  name = \"One\"\n}\n"

	plan(account+hub("flow = {}")+thing("name = \"One\"\nregion = \"eu\""),
		"Warning: This project doesn't allow importing accounts", "An admin can turn it on.")
	w.run("apply", "plan")

	plan(account+hub(`flow = { audiences = [{ key = "a" }] }`)+thing("name = \"One\"\nregion = \"us\""),
		"Warning: metorial_thing Will Be Replaced", "Everybody gets disconnected.",
		"Warning: Problems in `flow`", "Two tools disappear.")
	plan(account+hub(`flow = { strict = true }`), "Warning: Breaking Change", "tool removed: search")
	if output := w.failedPlan(main + account + hub(`flow = { audiences = [{ key = "a" }, { key = "bad" }] }`)); !strings.Contains(output, "This key is taken.") || !strings.Contains(output, "Error: Problem in `flow`") {
		t.Errorf("the plan should fail with the problem:\n%s", output)
	}
	plan(account+hub(``), "Warning: `flow` Is No Longer Managed")
}
