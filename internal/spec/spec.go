// Package spec holds the IaC spec that is generated in metorial-enterprise (scripts/iac/src/spec.ts
// describes the format).
package spec

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
)

const supportedVersion = 1

//go:embed metorial-iac.json
var embedded []byte

type Spec struct {
	SpecVersion int                    `json:"specVersion"`
	APIVersion  string                 `json:"apiVersion"`
	Resources   map[string]*Resource   `json:"resources"`
	DataSources map[string]*DataSource `json:"dataSources"`
}

type Codec string

const (
	CodecDynamic     Codec = "dynamic"
	CodecToolFilters Codec = "tool_filters"
	CodecProviderRef Codec = "provider_ref"
	CodecSourceDir   Codec = "source_dir"
	CodecSourceHash  Codec = "source_hash"
	// CodecJSON is text with JSON in it, for any value inside of a list.
	CodecJSON Codec = "json"
)

type Type struct {
	Type       string                `json:"type"`
	Enum       []string              `json:"enum,omitempty"`
	Element    *Type                 `json:"element,omitempty"`
	Attributes map[string]*Attribute `json:"attributes,omitempty"`
	Tagged     []string              `json:"tagged,omitempty"`
}

type Mode string

const (
	Required         Mode = "required"
	Optional         Mode = "optional"
	OptionalComputed Mode = "optional_computed"
	Computed         Mode = "computed"
)

type Attribute struct {
	Type
	Description string          `json:"description,omitempty"`
	Mode        Mode            `json:"mode"`
	Default     json.RawMessage `json:"default,omitempty"`
	Read        Read            `json:"read,omitzero"`
	Source      string          `json:"source,omitempty"`
	Codec       Codec           `json:"codec,omitempty"`
	Sensitive   bool            `json:"sensitive,omitempty"`
	WriteOnly   *WriteOnly      `json:"writeOnly,omitempty"`
	OnChange    string          `json:"onChange,omitempty"`
	Clear       json.RawMessage `json:"clear,omitempty"`
	Ref         string          `json:"ref,omitempty"`
	Stable      bool            `json:"stable,omitempty"`
	Keys        string          `json:"keys,omitempty"`
}

type WriteOnly struct {
	Version string `json:"version"`
}

// Read is a path in the response, or `false` for something the API never returns.
type Read struct {
	Path  string
	Never bool
}

func (r *Read) UnmarshalJSON(data []byte) error {
	if string(data) == "false" {
		r.Never = true
		return nil
	}
	return json.Unmarshal(data, &r.Path)
}

// Node builds one value of a request. Exactly one kind of it is set.
type Node struct {
	Attr    string           `json:"attr,omitempty"`
	Value   json.RawMessage  `json:"value,omitempty"`
	Object  map[string]*Node `json:"object,omitempty"`
	Whole   bool             `json:"whole,omitempty"`
	Each    string           `json:"each,omitempty"`
	Item    *Node            `json:"item,omitempty"`
	OneOf   []Variant        `json:"oneOf,omitempty"`
	Added   string           `json:"added,omitempty"`
	Removed string           `json:"removed,omitempty"`
	Result  string           `json:"result,omitempty"`
}

type Variant struct {
	Has  []string `json:"has"`
	Not  []string `json:"not,omitempty"`
	Node *Node    `json:"node"`
}

type Call struct {
	Method string           `json:"method"`
	Path   string           `json:"path"`
	Query  map[string]*Node `json:"query,omitempty"`
	Body   map[string]*Node `json:"body,omitempty"`
}

type Wait struct {
	Read           *Call    `json:"read,omitempty"`
	Path           string   `json:"path"`
	Until          []string `json:"until"`
	Fail           []string `json:"fail"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
	Message        string   `json:"message,omitempty"`
	Log            *WaitLog `json:"log,omitempty"`
}

type WaitLog struct {
	Find Call   `json:"find"`
	Get  Call   `json:"get"`
	Path string `json:"path"`
}

const (
	SendChanged = "changed"
	SendAll     = "all"
)

type Step struct {
	Call
	When []string `json:"when,omitempty"`
	If   string   `json:"if,omitempty"`
	Send string   `json:"send"`
	Wait *Wait    `json:"wait,omitempty"`
}

type Part struct {
	Attribute string   `json:"attribute"`
	Source    string   `json:"source"`
	Set       Step     `json:"set"`
	After     []string `json:"after"`
	Preview   *Preview `json:"preview,omitempty"`
}

type Preview struct {
	Call     Call   `json:"call"`
	Problems string `json:"problems"`
	Breaking string `json:"breaking"`
	Confirm  string `json:"confirm"`
	Changes  string `json:"changes"`
}

type Gone struct {
	Path    string   `json:"path"`
	Values  []string `json:"values,omitempty"`
	Present bool     `json:"present,omitempty"`
}

type ReadCall struct {
	Call Call `json:"call"`
	List bool `json:"list,omitempty"`
}

type Resource struct {
	Description    string                `json:"description"`
	Notes          string                `json:"notes,omitempty"`
	Area           string                `json:"area"`
	ImportID       []string              `json:"importId"`
	Attributes     map[string]*Attribute `json:"attributes"`
	ExactlyOneOf   []ExactlyOneOf        `json:"exactlyOneOf,omitempty"`
	AtMostOneOf    [][]string            `json:"atMostOneOf,omitempty"`
	OnlyWith       []OnlyWith            `json:"onlyWith,omitempty"`
	Unread         []Unread              `json:"unread,omitempty"`
	Gone           *Gone                 `json:"gone,omitempty"`
	Requires       *Requires             `json:"requires,omitempty"`
	Unique         *Unique               `json:"unique,omitempty"`
	Reads          map[string]*ReadCall  `json:"reads,omitempty"`
	ReplaceWarning string                `json:"replaceWarning,omitempty"`
	Setting        *Setting              `json:"setting,omitempty"`
	Operations     Operations            `json:"operations"`
	Parts          []Part                `json:"parts"`
	Files          *Files                `json:"files,omitempty"`
}

// Files are kept in step with a folder.
type Files struct {
	Attribute string `json:"attribute"`
	List      Call   `json:"list"`
	Change    Call   `json:"change"`
	Required  string `json:"required"`
}

type ExactlyOneOf struct {
	Groups          [][]string `json:"groups"`
	ReplaceOnSwitch bool       `json:"replaceOnSwitch,omitempty"`
}

type OnlyWith struct {
	Attribute string   `json:"attribute"`
	With      []string `json:"with"`
}

type Unread struct {
	Path       string   `json:"path"`
	Value      string   `json:"value"`
	Attributes []string `json:"attributes"`
}

type Requires struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

type Unique struct {
	List   Call     `json:"list"`
	Match  []string `json:"match"`
	Except *Except  `json:"except,omitempty"`
}

type Except struct {
	Path  string `json:"path"`
	Value string `json:"value"`
}

type Setting struct {
	Path    string `json:"path"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

type Operations struct {
	Create      Step   `json:"create"`
	AfterCreate []Step `json:"afterCreate"`
	Read        Call   `json:"read"`
	Update      []Step `json:"update"`
	Delete      Call   `json:"delete"`
}

type DataSource struct {
	Description string                `json:"description"`
	Area        string                `json:"area"`
	By          []string              `json:"by"`
	Parents     []string              `json:"parents"`
	Read        Call                  `json:"read"`
	Find        *Find                 `json:"find,omitempty"`
	Gone        *Gone                 `json:"gone,omitempty"`
	Attributes  map[string]*Attribute `json:"attributes"`
	Reads       map[string]*ReadCall  `json:"reads,omitempty"`
}

type Find struct {
	List Call `json:"list"`
}

// Embedded returns the spec that this version of the provider was built with.
func Embedded() (*Spec, error) {
	return Parse(embedded)
}

func Parse(data []byte) (*Spec, error) {
	var version struct {
		SpecVersion int `json:"specVersion"`
	}
	if err := json.Unmarshal(data, &version); err != nil {
		return nil, fmt.Errorf("the IaC spec isn't valid JSON: %w", err)
	}
	if version.SpecVersion != supportedVersion {
		return nil, fmt.Errorf(
			"the IaC spec has version %d, but this provider only knows version %d",
			version.SpecVersion, supportedVersion,
		)
	}

	result := &Spec{}
	if err := json.Unmarshal(data, result); err != nil {
		return nil, fmt.Errorf("the IaC spec can't be read: %w", err)
	}

	for _, name := range SortedKeys(result.Resources) {
		if err := checkAttributes(name, result.Resources[name].Attributes, false); err != nil {
			return nil, err
		}
		for _, step := range result.Resources[name].Operations.Update {
			if step.If != "" && step.If != "set" && step.If != "was_set" {
				return nil, fmt.Errorf("%s has a step with `if: %s`, which this provider doesn't know", name, step.If)
			}
		}
	}
	for _, name := range SortedKeys(result.DataSources) {
		if err := checkAttributes("data."+name, result.DataSources[name].Attributes, false); err != nil {
			return nil, err
		}
	}

	return result, nil
}

func checkAttributes(where string, attributes map[string]*Attribute, untyped bool) error {
	for _, name := range SortedKeys(attributes) {
		attribute := attributes[name]
		path := where + "." + name

		switch attribute.Codec {
		case "", CodecDynamic, CodecToolFilters, CodecProviderRef, CodecSourceDir, CodecSourceHash,
			CodecJSON:
		default:
			return fmt.Errorf("%s has the codec %q, which this provider doesn't know", path, attribute.Codec)
		}

		switch attribute.OnChange {
		case "", "replace", "replace_host", "replace_on_clear":
		default:
			return fmt.Errorf("%s has the onChange %q, which this provider doesn't know", path, attribute.OnChange)
		}

		if untyped && attribute.WriteOnly != nil {
			return fmt.Errorf("%s is write-only, but sits in a list with values of any type", path)
		}
		if attribute.Type.Type == "set" && attribute.WriteOnly != nil {
			return fmt.Errorf("%s is a write-only set, which Terraform doesn't support", path)
		}
		if err := checkType(path, &attribute.Type, untyped); err != nil {
			return err
		}
	}
	return nil
}

func checkType(path string, t *Type, untyped bool) error {
	switch t.Type {
	case "string", "number", "integer", "bool", "dynamic":
		return nil
	case "map":
		if t.Element == nil {
			return nil
		}
		if t.Element.Type != "object" {
			return fmt.Errorf("%s is a map of %s, which this provider doesn't know", path, t.Element.Type)
		}
		return checkType(path, t.Element, untyped || t.IsUntyped())
	case "list", "set":
		if t.Element == nil {
			return fmt.Errorf("%s is a %s without an element", path, t.Type)
		}
		return checkType(path, t.Element, untyped || t.IsUntyped())
	case "object":
		return checkAttributes(path, t.Attributes, untyped)
	default:
		return fmt.Errorf("%s has the type %q, which this provider doesn't know", path, t.Type)
	}
}

// IsUntyped says that Terraform can't have a type for it: it is any JSON, or a list with any JSON
// somewhere inside. Those are dynamic for Terraform and the provider checks their shape itself.
func (t *Type) IsUntyped() bool {
	switch t.Type {
	case "dynamic":
		return true
	case "list", "set":
		return t.Element.containsUntyped()
	case "map":
		return t.Element != nil && t.Element.containsUntyped()
	default:
		return false
	}
}

func (t *Type) containsUntyped() bool {
	if t.Type == "object" {
		for _, attribute := range t.Attributes {
			if attribute.containsUntyped() {
				return true
			}
		}
		return false
	}
	return t.IsUntyped()
}

func SortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
