package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/metorial/terraform-provider-metorial/internal/client"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

// builder turns the calls of the spec into requests.
type builder struct {
	attributes attributes
	// wanted has the plan together with the write-only values of the config.
	wanted object
	// prior is the state, or nil while creating.
	prior object
	// results are the responses of the calls so far.
	results []any
}

// attributeError is a problem with the value of an attribute, found before anything was sent.
type attributeError struct {
	path string
	err  error
}

func (e *attributeError) Error() string { return e.err.Error() }

// element is what `./` counts from inside `each`.
type element struct {
	attributes attributes
	value      any
	path       string
}

type built struct {
	value any
	// include: the key belongs into the request.
	include bool
	// constant: it doesn't depend on an attribute, so alone it is no reason to send something.
	constant bool
}

// fieldSources says which attribute a place in the body came from: `config.client_id` → `client_id`.
type fieldSources map[string]string

func (b *builder) lookup(dotted string, in *element) (attribute *spec.Attribute, siblings attributes, value any, path string) {
	if relative, ok := strings.CutPrefix(dotted, "./"); ok && in != nil {
		attribute, siblings = findAttribute(in.attributes, relative)
		return attribute, siblings, getPath(asObject(in.value), relative), in.path + "." + relative
	}
	attribute, siblings = findAttribute(b.attributes, dotted)
	return attribute, siblings, getPath(b.wanted, dotted), dotted
}

func isSet(value any) bool {
	return value != nil && !isUnknown(value)
}

// changed compares the plan with the state. Write-only values change with their version, folders
// with their hash.
func (b *builder) changed(dotted string) bool {
	attribute, siblings := findAttribute(b.attributes, dotted)
	if attribute == nil {
		return false
	}
	return b.valueChanged(attribute, siblings, dotted)
}

func (b *builder) valueChanged(attribute *spec.Attribute, siblings attributes, dotted string) bool {
	if attribute.WriteOnly != nil {
		if b.prior == nil {
			return isSet(getPath(b.wanted, dotted))
		}
		return b.changed(attribute.WriteOnly.Version)
	}

	wanted := getPath(b.wanted, dotted)
	if isUnknown(wanted) {
		return false
	}
	if b.prior == nil {
		return wanted != nil
	}
	prior := getPath(b.prior, dotted)

	if attribute.Codec == spec.CodecSourceDir {
		if hash := sourceHashOf(siblings); hash != "" && wanted != nil && prior != nil {
			return b.changed(sibling(dotted, hash))
		}
	}

	if attribute.Type.Type == "object" {
		if (wanted == nil) != (prior == nil) {
			return true
		}
		for _, name := range spec.SortedKeys(attribute.Attributes) {
			if b.valueChanged(attribute.Attributes[name], attribute.Attributes, dotted+"."+name) {
				return true
			}
		}
		return false
	}

	return !fits(&attribute.Type, wanted, prior)
}

func (b *builder) body(nodes map[string]*spec.Node, send string) (object, fieldSources, error) {
	sources := fieldSources{}
	result, err := b.fields(nodes, send, send == spec.SendAll, nil, "", sources)
	return result.value.(object), sources, err
}

// fields builds the keys of an object. Constants only stay next to something that is sent.
func (b *builder) fields(
	nodes map[string]*spec.Node, send string, keepConstants bool, in *element, at string, sources fieldSources,
) (built, error) {
	fields, constants, sent, dynamic := object{}, object{}, false, false

	for _, name := range spec.SortedKeys(nodes) {
		value, err := b.node(nodes[name], send, in, joinPath(at, name), sources)
		if err != nil {
			return built{value: fields}, err
		}

		dynamic = dynamic || !value.constant
		switch {
		case !value.include:
		case value.constant:
			constants[name] = value.value
		default:
			fields[name] = value.value
			sent = true
		}
	}

	if sent || keepConstants || !dynamic {
		for name, value := range constants {
			fields[name] = value
		}
	}
	return built{value: fields, include: sent || (len(fields) > 0), constant: !dynamic}, nil
}

func (b *builder) node(node *spec.Node, send string, in *element, at string, sources fieldSources) (built, error) {
	switch {
	case node.Attr != "":
		return b.attribute(node.Attr, send, in, at, sources)
	case node.Object != nil:
		return b.object(node, send, in, at, sources)
	case node.Each != "":
		return b.each(node, send, in, at, sources)
	case node.OneOf != nil:
		return b.oneOf(node, send, in, at, sources)
	case node.Added != "":
		return b.difference(node.Added, b.wanted, b.prior, at, sources)
	case node.Removed != "":
		return b.difference(node.Removed, b.prior, b.wanted, at, sources)
	case node.Result != "":
		value := b.result(node.Result)
		return built{value: value, include: value != nil, constant: true}, nil
	default:
		return built{value: toJSON(parseJSON(node.Value)), include: true, constant: true}, nil
	}
}

func (b *builder) attribute(dotted, send string, in *element, at string, sources fieldSources) (built, error) {
	attribute, _, value, path := b.lookup(dotted, in)
	if attribute == nil {
		return built{}, fmt.Errorf("the spec sends `%s`, which isn't an attribute", dotted)
	}
	sources[at] = path

	if send == spec.SendChanged && !strings.HasPrefix(dotted, "./") {
		if !b.changed(dotted) {
			return built{}, nil
		}
		if value == nil {
			if attribute.WriteOnly != nil && isSet(getPath(b.wanted, attribute.WriteOnly.Version)) {
				return built{}, &attributeError{path: path, err: fmt.Errorf(
					"`%s` changed, but there is no value to send", attribute.WriteOnly.Version)}
			}
			return built{value: clearValue(attribute), include: true}, nil
		}
	}
	if !isSet(value) {
		return clearInItem(attribute, value, in), nil
	}

	encoded, err := b.encode(&attribute.Type, attribute.Codec, value)
	if err != nil {
		return built{}, &attributeError{path: path, err: err}
	}
	return built{value: encoded, include: true}, nil
}

// clearInItem is for APIs that keep the old value of an item if a key isn't there. The spec then has
// a `clear` for the attribute, and it is sent whenever the attribute isn't set.
func clearInItem(attribute *spec.Attribute, value any, in *element) built {
	if in == nil || value != nil || len(attribute.Clear) == 0 {
		return built{}
	}
	return built{value: clearValue(attribute), include: true}
}

func clearValue(attribute *spec.Attribute) any {
	if attribute == nil || len(attribute.Clear) == 0 {
		return nil
	}
	return toJSON(parseJSON(attribute.Clear))
}

func (b *builder) object(node *spec.Node, send string, in *element, at string, sources fieldSources) (built, error) {
	container := containerOf(node)
	if container != "" {
		attribute, _, value, path := b.lookup(container, in)
		sources[at] = path

		if attribute != nil && !isSet(value) {
			cleared := send == spec.SendChanged && value == nil && in == nil && b.changed(container)
			return built{value: clearValue(attribute), include: cleared}, nil
		}
	}

	// It is replaced as a whole, so a cleared key is one that isn't there.
	if node.Whole && send == spec.SendChanged {
		partial, err := b.fields(node.Object, send, false, in, at, sources)
		if err != nil || !partial.include || partial.constant {
			return partial, err
		}
		send = spec.SendAll
	}

	result, err := b.fields(node.Object, send, send == spec.SendAll && container != "", in, at, sources)
	if send == spec.SendAll && container != "" {
		result.include = true
	}
	return result, err
}

// containerOf is the object attribute that all attributes of a node sit in, or empty.
func containerOf(node *spec.Node) string {
	var common []string
	first := true

	var visit func(node *spec.Node)
	add := func(dotted string) {
		names := strings.Split(strings.TrimPrefix(dotted, "./"), ".")
		names = names[:len(names)-1]
		if first {
			common, first = names, false
			return
		}
		length := 0
		for length < len(common) && length < len(names) && common[length] == names[length] {
			length++
		}
		common = common[:length]
	}
	visit = func(node *spec.Node) {
		switch {
		case node.Attr != "":
			add(node.Attr)
		case node.Each != "":
			add(node.Each)
		case node.Added != "":
			add(node.Added)
		case node.Removed != "":
			add(node.Removed)
		}
		for _, child := range node.Object {
			visit(child)
		}
		for _, variant := range node.OneOf {
			for _, has := range variant.Has {
				add(has)
			}
		}
	}
	visit(node)

	if len(common) == 0 {
		return ""
	}
	if isRelative(node) {
		return "./" + strings.Join(common, ".")
	}
	return strings.Join(common, ".")
}

func isRelative(node *spec.Node) bool {
	for _, dotted := range []string{node.Attr, node.Each} {
		if strings.HasPrefix(dotted, "./") {
			return true
		}
	}
	for _, child := range node.Object {
		if isRelative(child) {
			return true
		}
	}
	for _, variant := range node.OneOf {
		for _, has := range variant.Has {
			if strings.HasPrefix(has, "./") {
				return true
			}
		}
	}
	return false
}

func (b *builder) each(node *spec.Node, send string, in *element, at string, sources fieldSources) (built, error) {
	attribute, _, value, path := b.lookup(node.Each, in)
	if attribute == nil || attribute.Element == nil {
		return built{}, fmt.Errorf("the spec goes through `%s`, which isn't a list or map of objects", node.Each)
	}
	sources[at] = path

	if send == spec.SendChanged && in == nil {
		if !b.changed(node.Each) {
			return built{}, nil
		}
		if value == nil {
			return built{value: clearValue(attribute), include: true}, nil
		}
	}
	if !isSet(value) {
		return clearInItem(attribute, value, in), nil
	}

	item := func(key string, value any) (any, error) {
		inner := &element{attributes: attribute.Element.Attributes, value: value, path: path + "." + key}
		place := at + "." + key
		sources[place] = inner.path

		if node.Item.Object != nil {
			encoded, err := b.fields(node.Item.Object, spec.SendAll, true, inner, place, sources)
			return encoded.value, err
		}
		encoded, err := b.node(node.Item, spec.SendAll, inner, place, sources)
		return encoded.value, err
	}

	if attribute.Type.Type == "map" {
		result := object{}
		for _, key := range spec.SortedKeys(asObject(value)) {
			encoded, err := item(key, asObject(value)[key])
			if err != nil {
				return built{}, err
			}
			result[key] = encoded
		}
		return built{value: result, include: true}, nil
	}

	result := []any{}
	for i, element := range asList(value) {
		encoded, err := item(strconv.Itoa(i), element)
		if err != nil {
			return built{}, err
		}
		result = append(result, encoded)
	}
	return built{value: result, include: true}, nil
}

func (b *builder) oneOf(node *spec.Node, send string, in *element, at string, sources fieldSources) (built, error) {
	all := func(paths []string, wanted bool) bool {
		for _, dotted := range paths {
			if _, _, value, _ := b.lookup(dotted, in); isSet(value) != wanted {
				return false
			}
		}
		return true
	}

	for _, variant := range node.OneOf {
		if !all(variant.Has, true) || !all(variant.Not, false) {
			continue
		}

		// The variant wasn't there before, so it needs all of its keys and not only the changed ones.
		if send == spec.SendChanged && in == nil && b.prior != nil {
			for _, dotted := range variant.Has {
				if getPath(b.prior, dotted) == nil {
					send = spec.SendAll
				}
			}
		}
		return b.node(variant.Node, send, in, at, sources)
	}
	return built{}, nil
}

// difference has the elements of one side that the other one doesn't have.
func (b *builder) difference(dotted string, of, without object, at string, sources fieldSources) (built, error) {
	attribute, _ := findAttribute(b.attributes, dotted)
	if attribute == nil || attribute.Element == nil {
		return built{}, fmt.Errorf("the spec compares `%s`, which isn't a list", dotted)
	}
	sources[at] = dotted

	rest := asList(getPath(without, dotted))
	result := []any{}
	for _, item := range asList(getPath(of, dotted)) {
		if !(comparer{}).contains(attribute.Element, rest, item) {
			encoded, err := b.encode(attribute.Element, attribute.Codec, item)
			if err != nil {
				return built{}, &attributeError{path: dotted, err: err}
			}
			result = append(result, encoded)
		}
	}
	return built{value: result, include: len(result) > 0}, nil
}

func (c comparer) contains(element *spec.Type, list []any, wanted any) bool {
	for _, item := range list {
		if c.equal(element, wanted, item) {
			return true
		}
	}
	return false
}

func (b *builder) result(path string) any {
	path = strings.TrimPrefix(path, "result.")
	for i := len(b.results) - 1; i >= 0; i-- {
		if value := resolve(b.results[i], path); value != nil {
			return value
		}
	}
	return nil
}

// encode writes the value of an attribute the way the API takes it.
func (b *builder) encode(t *spec.Type, codec spec.Codec, value any) (any, error) {
	switch codec {
	case spec.CodecSourceDir:
		folder, _ := value.(string)
		files, err := readSource(folder)
		if err != nil {
			return nil, err
		}
		return sourceBody(files), nil
	case spec.CodecJSON:
		text, _ := value.(string)
		if !json.Valid([]byte(text)) {
			return nil, errors.New("it isn't valid JSON")
		}
		return toJSON(parseJSON([]byte(text))), nil
	}

	switch t.Type {
	case "list", "set":
		result := []any{}
		for _, item := range asList(value) {
			encoded, err := b.encode(t.Element, "", item)
			if err != nil {
				return nil, err
			}
			result = append(result, encoded)
		}
		return result, nil
	case "object":
		result := object{}
		fields := asObject(value)
		versions := versionsIn(t.Attributes)
		for _, name := range spec.SortedKeys(t.Attributes) {
			attribute := t.Attributes[name]
			field := fields[name]
			if !isSet(field) || versions[name] || attribute.Codec == spec.CodecSourceHash {
				continue
			}
			encoded, err := b.encode(&attribute.Type, attribute.Codec, field)
			if err != nil {
				return nil, err
			}
			result[name] = encoded
		}
		for _, name := range t.Tagged {
			if fields[name] != nil {
				result["type"] = name
			}
		}
		return result, nil
	case "map":
		result := object{}
		for name, field := range asObject(value) {
			if !isSet(field) {
				continue
			}
			encoded, err := b.encode(elementOf(t), "", field)
			if err != nil {
				return nil, err
			}
			result[name] = encoded
		}
		return result, nil
	default:
		return toJSON(value), nil
	}
}

func versionsIn(all attributes) map[string]bool {
	result := map[string]bool{}
	for _, attribute := range all {
		if attribute.WriteOnly != nil {
			result[lastName(attribute.WriteOnly.Version)] = true
		}
	}
	return result
}

var placeholder = regexp.MustCompile(`\{([^}]+)\}`)

// request fills in the path and the query. Values in `extra` come first: `found.id`.
func (b *builder) request(call *spec.Call, extra map[string]any) (client.Request, error) {
	var missing string
	path := placeholder.ReplaceAllStringFunc(call.Path, func(match string) string {
		name := match[1 : len(match)-1]

		value, ok := extra[name]
		if !ok {
			if inResult, isResult := strings.CutPrefix(name, "result."); isResult {
				value = b.result(inResult)
			} else {
				value = getPath(b.wanted, name)
				if !isSet(value) && b.prior != nil {
					value = getPath(b.prior, name)
				}
			}
		}

		text := queryText(value)
		if text == "" {
			missing = name
		}
		return url.PathEscape(text)
	})
	if missing != "" {
		return client.Request{}, fmt.Errorf("`%s` is needed for the request %s, but isn't known", missing, call.Path)
	}

	query := url.Values{}
	for _, name := range spec.SortedKeys(call.Query) {
		value, err := b.node(call.Query[name], spec.SendAll, nil, name, fieldSources{})
		if err != nil {
			return client.Request{}, err
		}
		if !value.include {
			continue
		}
		if list, ok := value.value.([]any); ok {
			for _, item := range list {
				query.Add(name, queryText(item))
			}
			continue
		}
		query.Set(name, queryText(value.value))
	}

	return client.Request{Method: call.Method, Path: path, Query: query}, nil
}

func queryText(value any) string {
	switch value := toJSON(value).(type) {
	case nil:
		return ""
	case string:
		return value
	default:
		text, _ := json.Marshal(value)
		return string(text)
	}
}
