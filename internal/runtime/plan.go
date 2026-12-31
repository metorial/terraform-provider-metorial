package runtime

import (
	"net/url"
	"strings"

	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

// planner works out the planned values from the config and the state.
type planner struct {
	attributes attributes
	config     object
	state      object
	// updating: something changes, so what the server decides may change as well.
	updating bool
	// settled has the sources whose values can't change, because their part isn't set.
	settled map[string]bool
	// sameProvider says whether two references name the same provider.
	sameProvider func(a, b string) bool
	// hash returns the hash of a folder, or unknown.
	hash func(path string, folder any) any
}

func (p *planner) plan() object {
	return p.fields(p.attributes, p.config, p.state, p.state == nil, "")
}

func (p *planner) fields(all attributes, config, state object, creating bool, path string) object {
	result := object{}
	for name, attribute := range all {
		result[name] = p.attribute(attribute, all, config, state, name, creating, joinPath(path, name))
	}
	return result
}

func (p *planner) attribute(
	a *spec.Attribute, siblings attributes, config, state object, name string, creating bool, path string,
) any {
	written, before := config[name], state[name]

	if a.WriteOnly != nil {
		return nil
	}
	if a.Codec == spec.CodecSourceHash {
		return p.hash(path, config[sourceDirOf(siblings)])
	}
	if a.Mode == spec.Computed {
		return p.fromServer(a, before, creating)
	}

	if written == nil {
		if len(a.Default) > 0 {
			preset := parseJSON(a.Default)
			if equal(&a.Type, preset, before) {
				return before
			}
			if a.IsUntyped() && preset != nil {
				return untyped{raw: inferRaw(preset), value: preset}
			}
			return preset
		}
		if a.Mode == spec.OptionalComputed {
			return p.fromServer(a, before, creating)
		}
		return nil
	}
	if isUnknown(written) {
		return written
	}

	return p.written(&a.Type, a.Codec, written, before, creating, path)
}

func (p *planner) fromServer(a *spec.Attribute, before any, creating bool) any {
	if creating {
		// Without the part, the API may still have something there.
		root, _, _ := strings.Cut(a.Keys, ".")
		if a.Keys != "" && p.config[strings.TrimSuffix(root, "[]")] != nil {
			return p.keyed(a, nil)
		}
		return unknown{}
	}
	if a.Stable || !p.updating || p.settled[a.Source] {
		return before
	}
	if a.Keys != "" {
		return p.keyed(a, before)
	}
	return unknown{}
}

// keyed plans a map whose keys come from the config: values of keys that stay are known.
func (p *planner) keyed(a *spec.Attribute, before any) any {
	keys, known := collect(p.config, strings.Split(a.Keys, "."))
	if !known {
		return unknown{}
	}
	old, result := asObject(before), object{}
	for _, key := range keys {
		if value := old[key]; value != nil {
			result[key] = value
		} else {
			result[key] = unknown{}
		}
	}
	return result
}

// collect returns the texts at a path like `flow.audiences[].key`, or false if one isn't known yet.
func collect(value any, path []string) ([]string, bool) {
	value = unwrap(value)
	if isUnknown(value) {
		return nil, false
	}
	if value == nil {
		return nil, true
	}
	if len(path) == 0 {
		text, ok := value.(string)
		return []string{text}, ok
	}

	name, isList := strings.CutSuffix(path[0], "[]")
	next := unwrap(asObject(value)[name])
	if !isList {
		return collect(next, path[1:])
	}
	if isUnknown(next) {
		return nil, false
	}
	result := []string{}
	for _, element := range asList(next) {
		texts, known := collect(element, path[1:])
		if !known {
			return nil, false
		}
		result = append(result, texts...)
	}
	return result, true
}

// written plans a value from the config. Terraform wants it back unchanged, or the one from the
// state if both mean the same.
func (p *planner) written(t *spec.Type, codec spec.Codec, written, before any, creating bool, path string) any {
	if t.IsUntyped() {
		if before != nil && equal(t, written, before) {
			return before
		}
		return written
	}

	switch {
	case t.Type == "object":
		return p.fields(t.Attributes, asObject(written), asObject(before), creating || before == nil, path)
	case t.Type == "list" && t.Element.Type == "object":
		result, others := []any{}, asList(before)
		for i, element := range asList(written) {
			var other any
			if i < len(others) {
				other = others[i]
			}
			result = append(result, p.element(t.Element, element, other, creating, path))
		}
		return result
	case t.Type == "map" && t.Element != nil:
		result, others := object{}, asObject(before)
		for key, element := range asObject(written) {
			result[key] = p.element(t.Element, element, others[key], creating, path)
		}
		return result
	case t.Type == "set" && t.Element.Type == "object":
		result, others := []any{}, asList(before)
		for _, element := range asList(written) {
			var other any
			for _, candidate := range others {
				if fits(t.Element, p.element(t.Element, element, nil, creating, path), candidate) {
					other = candidate
					break
				}
			}
			result = append(result, p.element(t.Element, element, other, creating, path))
		}
		return result
	}

	if before != nil && (equal(t, written, before) || (codec == spec.CodecJSON && sameJSON(written, before))) {
		return before
	}
	if codec == spec.CodecProviderRef {
		reference, isText := written.(string)
		other, wasText := before.(string)
		if isText && wasText && p.sameProvider(reference, other) {
			return before
		}
	}
	return written
}

func (p *planner) element(t *spec.Type, written, before any, creating bool, path string) any {
	if written == nil || isUnknown(written) {
		return written
	}
	return p.fields(t.Attributes, asObject(written), asObject(before), creating || before == nil, path+"[]")
}

// replaced returns the attributes whose change needs a new resource. What the API never returns is
// null after an import. That isn't a change, so `unreadable` leaves those out.
func replaced(r *spec.Resource, planned, state object, unreadable map[string]bool) []string {
	result := []string{}

	var visit func(all attributes, planned, state object, path string)
	visit = func(all attributes, planned, state object, path string) {
		for _, name := range spec.SortedKeys(all) {
			attribute, dotted := all[name], joinPath(path, name)
			after, before := planned[name], state[name]

			if before == nil && unreadable[dotted] {
				continue
			}
			if needsReplace(attribute, after, before) {
				result = append(result, dotted)
				continue
			}
			if attribute.Type.Type == "object" && after != nil && before != nil && !isUnknown(after) {
				visit(attribute.Attributes, asObject(after), asObject(before), dotted)
			}
		}
	}
	visit(r.Attributes, planned, state, "")

	for _, rule := range r.ExactlyOneOf {
		if !rule.ReplaceOnSwitch {
			continue
		}
		before, after := map[string]bool{}, []string{}
		for _, group := range rule.Groups {
			for _, dotted := range group {
				if getPath(state, dotted) != nil {
					before[dotted] = true
				}
				if getPath(planned, dotted) != nil {
					after = append(after, dotted)
				}
			}
		}
		for _, dotted := range after {
			if len(before) > 0 && !before[dotted] {
				result = append(result, dotted)
			}
		}
	}
	return result
}

func needsReplace(a *spec.Attribute, after, before any) bool {
	leftToServer := isUnknown(after) && a.Mode == spec.OptionalComputed
	switch a.OnChange {
	case "replace":
		return !leftToServer && !equal(&a.Type, after, before)
	case "replace_on_clear":
		if a.Type.Type == "set" {
			return isEmpty(after) && !isEmpty(before)
		}
		return after == nil && before != nil
	case "replace_host":
		if before == nil || after == nil || equal(&a.Type, after, before) {
			return false
		}
		next, isText := after.(string)
		previous, _ := before.(string)
		return !isText || hostOf(next) != hostOf(previous)
	default:
		return false
	}
}

func hostOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return address
	}
	return parsed.Host
}
