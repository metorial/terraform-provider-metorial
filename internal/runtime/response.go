package runtime

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/metorial/terraform-provider-metorial/internal/client"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

// reader turns responses into the values of the attributes. What the API can't tell, or tells in
// another way than somebody wrote it, stays as it was before.
type reader struct {
	ctx    context.Context
	client *client.Client
	// responses by the name of their source. The main one has no name.
	responses map[string]any
	// keep has the paths that stay as they were.
	keep map[string]bool
	err  error
}

// place is where an attribute sits.
type place struct {
	path string
	// response is what `read` counts from.
	response any
	// readBase and readable come from the object around it, for attributes without a `read`.
	readBase string
	readable bool
	// untyped: inside a value that is dynamic for Terraform as a whole.
	untyped bool
}

func (r *reader) all(all attributes, prior object) object {
	result := object{}
	for name, attribute := range all {
		result[name] = r.attribute(name, attribute, prior[name], place{
			path:     name,
			response: r.responses[attribute.Source],
			readable: true,
		})
	}
	return result
}

func (r *reader) attribute(name string, a *spec.Attribute, prior any, at place) any {
	if a.WriteOnly != nil {
		return nil
	}
	if a.Codec == spec.CodecSourceHash || r.keep[at.path] {
		return known(prior)
	}

	if a.Type.Type == "object" {
		return r.object(name, a, prior, at)
	}

	path := a.Read.Path
	if path == "" {
		if a.Read.Never || !at.readable {
			return known(prior)
		}
		path = joinPath(at.readBase, name)
	}

	value := r.convert(&a.Type, a.Codec, resolve(at.response, path), prior, at)
	return r.settle(a, value, prior, at)
}

func (r *reader) object(name string, a *spec.Attribute, prior any, at place) any {
	inner := at
	switch {
	case a.Read.Never:
		if prior == nil || isUnknown(prior) {
			return nil
		}
		inner.readable = false
	case a.Read.Path != "":
		if resolve(at.response, a.Read.Path) == nil {
			return r.settle(a, nil, prior, at)
		}
		inner.readable, inner.readBase = true, a.Read.Path
	case at.untyped || at.readBase != "":
		inner.readBase = joinPath(at.readBase, name)
	}

	result := r.fields(&a.Type, prior, inner)

	// An object that nobody wrote and that has nothing in it is no object.
	if prior == nil && isBlank(result) {
		return r.settle(a, nil, prior, at)
	}
	return r.settle(a, result, prior, at)
}

func (r *reader) fields(t *spec.Type, prior any, at place) object {
	before := asObject(prior)
	result := object{}
	for name, attribute := range t.Attributes {
		var value any
		if isUnknown(prior) {
			value = unknown{}
		} else {
			value = before[name]
		}

		inner := at
		inner.path = joinPath(at.path, name)
		result[name] = r.attribute(name, attribute, value, inner)
	}

	if len(t.Tagged) > 0 {
		tag, _ := resolve(at.response, joinPath(at.readBase, "type")).(string)
		for _, name := range t.Tagged {
			if tag != "" && name != tag {
				result[name] = nil
			}
		}
		if _, ok := t.Attributes[tag]; ok && result[tag] == nil {
			result[tag] = object{}
		}
	}
	return result
}

// convert brings a value of the response into the shape of its type.
func (r *reader) convert(t *spec.Type, codec spec.Codec, value, prior any, at place) any {
	if codec == spec.CodecToolFilters {
		value = toolFilters(value)
	}
	if value == nil {
		return nil
	}
	if codec == spec.CodecJSON {
		text, err := json.Marshal(value)
		if err != nil {
			r.fail("the API returned something for `%s` that can't be written as JSON", at.path)
			return nil
		}
		return string(text)
	}

	switch t.Type {
	case "list", "set":
		items, ok := value.([]any)
		if !ok {
			r.fail("the API returned something else than a list for `%s`", at.path)
			return nil
		}
		return r.elements(t, items, prior, at)
	case "map":
		fields, ok := value.(object)
		if !ok {
			r.fail("the API returned something else than an object for `%s`", at.path)
			return nil
		}
		result, before := object{}, asObject(prior)
		for name, field := range fields {
			switch {
			case field == nil:
			case t.Element == nil:
				result[name] = textOf(field)
			default:
				result[name] = r.fields(t.Element, before[name], place{
					path: at.path + "[]", response: field, readable: true, untyped: at.untyped || t.IsUntyped(),
				})
			}
		}
		return result
	case "string":
		return textOf(value)
	case "bool":
		if _, ok := value.(bool); !ok {
			r.fail("the API returned something else than true or false for `%s`", at.path)
			return nil
		}
		return value
	case "number", "integer":
		if _, ok := value.(json.Number); !ok {
			r.fail("the API returned something else than a number for `%s`", at.path)
			return nil
		}
		return fromJSON(value)
	default:
		return fromJSON(value)
	}
}

func (r *reader) elements(t *spec.Type, items []any, prior any, at place) []any {
	at.untyped = at.untyped || t.IsUntyped()
	before := asList(prior)
	used := map[int]bool{}

	read := func(item, prior any) any {
		inner := place{path: at.path + "[]", response: item, readable: true, untyped: at.untyped}
		if t.Element.Type == "object" {
			return r.fields(t.Element, prior, inner)
		}
		return r.convert(t.Element, "", item, prior, inner)
	}

	result := make([]any, len(items))
	for i, item := range items {
		if t.Type == "list" {
			var element any
			if isUnknown(prior) {
				element = unknown{}
			} else if i < len(before) {
				element = before[i]
			}
			result[i] = read(item, element)
			continue
		}

		matched := false
		for j, element := range before {
			if used[j] {
				continue
			}
			if value := read(item, element); fits(t.Element, element, value) {
				result[i], used[j], matched = value, true, true
				break
			}
		}
		if !matched {
			result[i] = read(item, nil)
		}
	}
	return result
}

// settle keeps what somebody wrote where the response means the same.
func (r *reader) settle(a *spec.Attribute, value, prior any, at place) any {
	if a.Codec == spec.CodecProviderRef {
		value = r.providerRef(value, prior, at)
	}

	// In an untyped list there is no unknown, so what the server picked can't show up either.
	if at.untyped && prior == nil && (a.Mode == spec.OptionalComputed || a.Mode == spec.Computed) {
		return nil
	}

	hasDefault := len(a.Default) > 0
	if hasDefault {
		preset := parseJSON(a.Default)
		if value == nil || (prior == nil && isEmpty(value) && isEmpty(preset)) {
			value = preset
		}
	}

	if a.Mode == spec.Required && value == nil {
		// It was given, so null means that it is empty.
		if prior != nil && isEmpty(prior) {
			return prior
		}
		switch a.Type.Type {
		case "map", "dynamic":
			value = object{}
		case "list", "set":
			value = []any{}
		}
	}

	free := isUnknown(prior)
	if !free && (equal(&a.Type, prior, value) || (a.Codec == spec.CodecJSON && sameJSON(prior, value))) {
		return prior
	}
	if a.Mode == spec.Optional && !hasDefault && !free {
		if isBlank(prior) && isBlank(value) {
			return prior
		}
		if prior == nil && len(a.Clear) > 0 && equal(&a.Type, parseJSON(a.Clear), value) {
			return nil
		}
	}

	if a.IsUntyped() && !at.untyped && value != nil {
		return untyped{raw: inferRaw(value), value: value}
	}
	return value
}

// providerRef keeps a slug as it was written while it names the provider in the response.
func (r *reader) providerRef(value, prior any, at place) any {
	id, _ := value.(string)
	reference, _ := prior.(string)
	if id == "" || reference == "" || id == reference {
		return value
	}

	resolved, err := r.client.ProviderID(r.ctx, reference)
	if err != nil {
		if !client.IsNotFound(err) {
			r.fail("`%s`: %w", at.path, err)
			return prior
		}
		return value
	}
	if resolved == id {
		return prior
	}
	return value
}

func (r *reader) fail(format string, values ...any) {
	if r.err == nil {
		r.err = fmt.Errorf(format, values...)
	}
}

// toolFilters: `{ type: 'filter', filters }` is a list, `{ type: 'allow_all' }` is nothing.
func toolFilters(value any) any {
	fields, ok := value.(object)
	if !ok {
		return value
	}
	return fields["filters"]
}

func textOf(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	text, _ := json.Marshal(value)
	return string(text)
}

// merge puts the values of the response into the unknown places of the plan. Terraform doesn't
// accept another value than the planned one, so those stay and their paths are returned.
func merge(t *spec.Type, planned, actual any, path string) (any, []string) {
	if isUnknown(planned) {
		return known(actual), nil
	}
	if !hasUnknown(planned) {
		if equal(t, planned, actual) {
			return planned, nil
		}
		return planned, []string{path}
	}

	switch t.Type {
	case "object":
		result, different := object{}, []string{}
		for _, name := range spec.SortedKeys(t.Attributes) {
			value, paths := merge(&t.Attributes[name].Type, asObject(planned)[name], asObject(actual)[name], joinPath(path, name))
			result[name] = value
			different = append(different, paths...)
		}
		return result, different
	case "list":
		result, different := []any{}, []string{}
		others := asList(actual)
		for i, element := range asList(planned) {
			var other any
			if i < len(others) {
				other = others[i]
			}
			value, paths := merge(t.Element, element, other, fmt.Sprintf("%s.%d", path, i))
			result = append(result, value)
			different = append(different, paths...)
		}
		return result, different
	case "map":
		// Terraform needs exactly the planned keys.
		result, different := object{}, []string{}
		others := asObject(actual)
		for _, key := range spec.SortedKeys(asObject(planned)) {
			other, found := others[key]
			value, paths := merge(elementOf(t), asObject(planned)[key], other, joinPath(path, key))
			if !found && len(paths) == 0 {
				paths = []string{joinPath(path, key)}
			}
			different = append(different, paths...)
			result[key] = value
		}
		if len(others) > len(result) && len(different) == 0 {
			different = append(different, path)
		}
		return result, different
	default:
		if fits(t, planned, actual) {
			return known(actual), nil
		}
		return known(planned), []string{path}
	}
}
