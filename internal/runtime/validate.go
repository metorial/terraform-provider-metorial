package runtime

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

// validator checks what Terraform's own types can't.
type validator struct {
	attributes  attributes
	diagnostics *diag.Diagnostics
}

func (v *validator) fail(dotted, title, detail string, values ...any) {
	v.diagnostics.AddAttributeError(diagnosticPath(v.attributes, dotted), title, fmt.Sprintf(detail, values...))
}

func (v *validator) resource(r *spec.Resource, config object) {
	v.values(r.Attributes, config, "", false)

	for _, rule := range r.ExactlyOneOf {
		v.exactlyOneOf(rule, config)
	}
	for _, rule := range r.AtMostOneOf {
		v.atMostOneOf(rule, config)
	}
	for _, rule := range r.OnlyWith {
		v.onlyWith(rule, config)
	}
}

func (v *validator) values(all attributes, config object, path string, untyped bool) {
	for _, name := range spec.SortedKeys(all) {
		attribute, dotted := all[name], joinPath(path, name)
		value := config[name]
		if untyped && value == nil && attribute.Mode == spec.Required {
			v.fail(dotted, "Missing Value", "`%s` is required.", dotted)
			continue
		}
		v.value(&attribute.Type, value, dotted, untyped)
		if text, ok := unwrap(value).(string); ok && attribute.Codec == spec.CodecJSON && !json.Valid([]byte(text)) {
			v.fail(dotted, "Invalid JSON", "`%s` has to be JSON. Write it with `jsonencode(...)`. Text needs quotes of its own there, too.", dotted)
		}
	}
}

func (v *validator) value(t *spec.Type, value any, path string, untyped bool) {
	if !isSet(value) {
		return
	}
	untyped = untyped || (t.IsUntyped() && t.Type != "dynamic")
	value = unwrap(value)

	if untyped && !hasShape(t, value) {
		v.fail(path, "Wrong Type", "`%s` has to be %s.", path, shapeName(t))
		return
	}

	switch t.Type {
	case "string":
		text, _ := value.(string)
		if len(t.Enum) > 0 && !slices.Contains(t.Enum, text) {
			v.fail(path, "Invalid Value", "`%s` is %q, but has to be one of %s.", path, text, quote(t.Enum))
		}
	case "list", "set":
		for i, element := range asList(value) {
			v.value(t.Element, element, path+"."+strconv.Itoa(i), untyped)
		}
	case "map":
		if t.Element != nil {
			for _, key := range spec.SortedKeys(asObject(value)) {
				v.value(t.Element, asObject(value)[key], path+"."+key, untyped)
			}
		}
	case "object":
		fields := asObject(value)
		if untyped {
			for _, name := range spec.SortedKeys(fields) {
				if t.Attributes[name] == nil {
					v.fail(path, "Unknown Argument", "`%s` has no argument `%s`. It takes %s.",
						path, name, quote(spec.SortedKeys(t.Attributes)))
				}
			}
		}
		v.values(t.Attributes, fields, path, untyped)
		v.tagged(t, fields, path)
	}
}

func hasShape(t *spec.Type, value any) bool {
	value = unwrap(value)
	switch t.Type {
	case "dynamic":
		return true
	case "string":
		_, ok := value.(string)
		return ok
	case "bool":
		_, ok := value.(bool)
		return ok
	case "number", "integer":
		return isNumber(value, t.Type == "integer")
	case "list", "set":
		_, ok := value.([]any)
		return ok
	default:
		_, ok := value.(object)
		return ok
	}
}

func shapeName(t *spec.Type) string {
	switch t.Type {
	case "string":
		return "a string"
	case "bool":
		return "true or false"
	case "number":
		return "a number"
	case "integer":
		return "a whole number"
	case "list", "set":
		return "a list"
	default:
		return "an object"
	}
}

func (v *validator) tagged(t *spec.Type, fields object, path string) {
	if len(t.Tagged) == 0 {
		return
	}
	set, open := []string{}, false
	for _, name := range t.Tagged {
		if isUnknown(fields[name]) {
			open = true
		} else if fields[name] != nil {
			set = append(set, name)
		}
	}
	if len(set) > 1 || (len(set) == 0 && !open) {
		v.fail(path, "Invalid Combination", "`%s` needs exactly one of %s.", path, quote(t.Tagged))
	}
}

// exactlyOneOf passes while something unknown could still make it right.
func (v *validator) exactlyOneOf(rule spec.ExactlyOneOf, config object) {
	members, set := []string{}, []string{}
	for _, group := range rule.Groups {
		for _, dotted := range group {
			if slices.Contains(members, dotted) {
				continue
			}
			members = append(members, dotted)
			if isSet(getPath(config, dotted)) {
				set = append(set, dotted)
			}
		}
	}

	// Inside of a list it can't be checked by path, and inside of a missing object it doesn't count.
	if strings.HasPrefix(members[0], "./") {
		return
	}
	container := parentOf(members[0])
	if container != "" && !isSet(getPath(config, container)) {
		return
	}

	for _, group := range rule.Groups {
		fitting := !slices.ContainsFunc(set, func(dotted string) bool { return !slices.Contains(group, dotted) })
		complete := !slices.ContainsFunc(group, func(dotted string) bool { return getPath(config, dotted) == nil })
		if fitting && complete {
			return
		}
	}

	at := container
	if len(set) > 0 {
		at = set[len(set)-1]
	}
	got := "None of them is set."
	if len(set) > 0 {
		got = "Set are " + quote(set) + "."
		if len(set) == 1 {
			got = "Only " + quote(set) + " is set."
		}
	}
	v.fail(at, "Invalid Combination", "Exactly one of these is needed: %s. %s", quoteGroups(rule.Groups), got)
}

func (v *validator) atMostOneOf(rule []string, config object) {
	set := []string{}
	for _, dotted := range rule {
		if value := getPath(config, dotted); isSet(value) && !isEmpty(value) {
			set = append(set, dotted)
		}
	}
	if len(set) > 1 {
		v.fail(set[len(set)-1], "Invalid Combination", "Only one of %s can be set. Set are %s.", quote(rule), quote(set))
	}
}

func (v *validator) onlyWith(rule spec.OnlyWith, config object) {
	if !isSet(getPath(config, rule.Attribute)) {
		return
	}
	for _, dotted := range rule.With {
		if getPath(config, dotted) != nil {
			return
		}
	}
	v.fail(rule.Attribute, "Invalid Combination", "`%s` is only allowed together with %s.",
		rule.Attribute, strings.ReplaceAll(quote(rule.With), ", ", " or "))
}
