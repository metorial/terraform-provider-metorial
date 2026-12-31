package acceptance

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	ctyjson "github.com/zclconf/go-cty/cty/json"

	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

const casesFolder = "cases"

// setting is one attribute of a config, as text.
type setting struct {
	name       string
	expression string
	parsed     hclsyntax.Expression
	// withNext is set by the comment `# with the next line` in changed.tf, for values that are only
	// valid together.
	withNext bool
	// stays is set by the comment `# stays` in full.tf, for values that have no other valid one.
	stays bool
}

// testCase is a folder in cases/. The README says what belongs into its files.
type testCase struct {
	name     string
	folder   string
	resource *spec.Resource
	setup    string
	full     []setting
	changed  []setting
	smallest []setting
	variants map[string][]setting
}

func loadCase(t *testing.T, name string, entry *spec.Resource) *testCase {
	t.Helper()
	folder, err := filepath.Abs(filepath.Join(casesFolder, name))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(folder); errors.Is(err, os.ErrNotExist) {
		return nil
	}

	result := &testCase{name: name, folder: folder, resource: entry, variants: map[string][]setting{}}
	if setup, err := os.ReadFile(filepath.Join(folder, "setup.tf")); err == nil {
		result.setup = string(setup)
	}
	result.full = settings(t, filepath.Join(folder, "full.tf"))
	result.changed = settings(t, filepath.Join(folder, "changed.tf"))

	if file := filepath.Join(folder, "minimal.tf"); exists(file) {
		result.smallest = settings(t, file)
	}
	files, err := filepath.Glob(filepath.Join(folder, "variant-*.tf"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		variant := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(file), "variant-"), ".tf")
		result.variants[variant] = settings(t, file)
	}
	return result
}

func exists(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

func settings(t *testing.T, file string) []setting {
	t.Helper()
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	parsed, diagnostics := hclsyntax.ParseConfig(source, file, hcl.InitialPos)
	if diagnostics.HasErrors() {
		t.Fatal(diagnostics)
	}

	result := []setting{}
	body := parsed.Body.(*hclsyntax.Body)
	for _, attribute := range body.Attributes {
		rest, _, _ := strings.Cut(string(source[attribute.Expr.Range().End.Byte:]), "\n")
		result = append(result, setting{
			withNext:   strings.Contains(rest, "# with the next line"),
			stays:      strings.Contains(rest, "# stays"),
			name:       attribute.Name,
			expression: string(attribute.Expr.Range().SliceBytes(source)),
			parsed:     attribute.Expr,
		})
	}
	sort.Slice(result, func(a, b int) bool {
		return result[a].parsed.Range().Start.Byte < result[b].parsed.Range().Start.Byte
	})
	return result
}

// problems says what the configs of a case don't cover.
func (c *testCase) problems() []string {
	result := []string{}
	report := func(format string, values ...any) { result = append(result, fmt.Sprintf(format, values...)) }

	inVariant := map[string]bool{}
	for _, variant := range c.variants {
		for _, setting := range variant {
			inVariant[setting.name] = true
		}
	}

	for _, name := range spec.SortedKeys(c.resource.Attributes) {
		attribute := c.resource.Attributes[name]
		if attribute.Mode == spec.Computed {
			continue
		}
		full, changed := find(c.full, name), find(c.changed, name)
		if full == nil {
			if !inVariant[name] {
				report("%s is neither in full.tf nor in a variant", name)
			}
			continue
		}
		if full.stays {
			continue
		}
		if changed == nil {
			report("%s is not in changed.tf", name)
		} else if changed.expression == full.expression {
			report("%s is the same in full.tf and changed.tf", name)
		}
		if isDefault(full, attribute) {
			report("%s has its default in full.tf, so clearing it would test nothing", name)
		}
	}

	covered, missing := map[string]bool{}, map[string]string{}
	for _, setting := range slices.Concat(slices.Collect(maps.Values(c.variants))...) {
		c.nested(setting.parsed, &c.resource.Attributes[setting.name].Type, setting.name, covered, map[string]string{})
	}
	for _, setting := range c.full {
		c.nested(setting.parsed, &c.resource.Attributes[setting.name].Type, setting.name, covered, missing)
	}
	for _, path := range spec.SortedKeys(missing) {
		if !covered[missing[path]] && !c.isAlternative(path) {
			report("%s is not in full.tf", path)
		}
	}
	for _, setting := range c.changed {
		if find(c.full, setting.name) == nil {
			report("%s is in changed.tf, but not in full.tf", setting.name)
		}
	}
	return result
}

// nested goes through an object, a list or a map and collects the attributes that are set and those
// that aren't. The same building block can be in several places, and one of them is enough. So they
// are told apart by the attribute they are in and their own name: `middleware.rate_limit`.
func (c *testCase) nested(expression hclsyntax.Expression, t *spec.Type, path string, covered map[string]bool, missing map[string]string) {
	switch typed := expression.(type) {
	case *hclsyntax.TupleConsExpr:
		if t.Element != nil {
			for _, item := range typed.Exprs {
				c.nested(item, t.Element, path, covered, missing)
			}
		}
	case *hclsyntax.ObjectConsExpr:
		if t.Type == "map" && t.Element != nil {
			for _, item := range typed.Items {
				c.nested(item.ValueExpr, t.Element, path, covered, missing)
			}
		}
		if t.Type != "object" {
			return
		}
		parent := path[strings.LastIndex(path, ".")+1:]
		for _, name := range spec.SortedKeys(t.Attributes) {
			attribute, dotted, key := t.Attributes[name], path+"."+name, parent+"."+name
			if attribute.Mode == spec.Computed {
				continue
			}
			missing[dotted] = key
			for _, item := range typed.Items {
				if hcl.ExprAsKeyword(item.KeyExpr) == name {
					covered[key] = true
					c.nested(item.ValueExpr, &attribute.Type, dotted, covered, missing)
				}
			}
		}
	}
}

// declarations are the variables that every config can use. The value of `secret` is searched for in
// plans and states.
const declarations = `
variable "run" { type = string }
variable "folder" { type = string }
variable "secret" {
  type      = string
  sensitive = true
  ephemeral = true
}
`

var variable = regexp.MustCompile(`\bvar\.(\w+)`)

// fixtures are the variables a config takes from the environment: `var.skill_id` is
// METORIAL_ACC_SKILL_ID. Those are things that Terraform can't create.
func fixtures(config string) (found map[string]string, missing []string) {
	found = map[string]string{}
	for _, match := range variable.FindAllStringSubmatch(config, -1) {
		name := match[1]
		if name == "run" || name == "folder" || name == "secret" || name == "github_client_secret" {
			continue
		}
		environment := "METORIAL_ACC_" + strings.ToUpper(name)
		if value := os.Getenv(environment); value != "" {
			found[name] = value
		} else if !slices.Contains(missing, environment) {
			missing = append(missing, environment)
		}
	}
	return found, missing
}

func find(settings []setting, name string) *setting {
	index := slices.IndexFunc(settings, func(s setting) bool { return s.name == name })
	if index < 0 {
		return nil
	}
	return &settings[index]
}

func isDefault(setting *setting, attribute *spec.Attribute) bool {
	if attribute.Default == nil {
		return false
	}
	value, diagnostics := setting.parsed.Value(nil)
	if diagnostics.HasErrors() {
		return false
	}
	encoded, err := ctyjson.Marshal(value, value.Type())
	if err != nil {
		return false
	}
	var got, wanted any
	if json.Unmarshal(encoded, &got) != nil || json.Unmarshal(attribute.Default, &wanted) != nil {
		return false
	}
	return reflect.DeepEqual(got, wanted)
}

// isAlternative says that exactly one of several attributes has to be set, and this is one of them.
func (c *testCase) isAlternative(name string) bool {
	for _, rule := range c.resource.ExactlyOneOf {
		for _, group := range rule.Groups {
			for _, path := range group {
				if path == name || strings.HasPrefix(path, name+".") && strings.Contains(name, ".") {
					return true
				}
			}
		}
	}
	return false
}

// versionOf returns the attribute that sends a write-only one again.
func (c *testCase) versionOf(name string) string {
	if attribute := c.resource.Attributes[name]; attribute != nil && attribute.WriteOnly != nil {
		return attribute.WriteOnly.Version
	}
	return ""
}

func (c *testCase) isVersion(name string) bool {
	for _, attribute := range c.resource.Attributes {
		if attribute.WriteOnly != nil && attribute.WriteOnly.Version == name {
			return true
		}
	}
	return false
}

// minimal is minimal.tf, or the values of full.tf that a resource can't do without.
func (c *testCase) minimal() []setting {
	if c.smallest != nil {
		return c.smallest
	}
	result := []setting{}
	for _, setting := range c.full {
		if c.resource.Attributes[setting.name].Mode == spec.Required || c.isAlternative(setting.name) {
			result = append(result, setting)
		}
	}
	return result
}

func (c *testCase) config(settings []setting) string {
	result := strings.Builder{}
	fmt.Fprintf(&result, "%s\n%s\n", declarations, c.setup)
	fmt.Fprintf(&result, "resource \"metorial_%s\" \"test\" {\n", c.name)
	for _, setting := range settings {
		fmt.Fprintf(&result, "  %s = %s\n", setting.name, setting.expression)
	}
	result.WriteString("}\n")
	return result.String()
}

// text is everything a case has, to find its variables.
func (c *testCase) text() string {
	result := []string{c.setup}
	for _, settings := range append(slices.Collect(maps.Values(c.variants)), c.full, c.changed, c.smallest) {
		for _, setting := range settings {
			result = append(result, setting.expression)
		}
	}
	return strings.Join(result, "\n")
}
