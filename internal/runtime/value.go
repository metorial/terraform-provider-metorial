// Package runtime is the one resource and the one data source that serve every entry of the spec.
//
// Values are plain Go values while it works on them: nil, bool, string, *big.Float, []any,
// map[string]any, `unknown` for something Terraform doesn't know yet, and `untyped` around values
// that are dynamic for Terraform.
package runtime

import (
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

type unknown struct{}

// untyped keeps the value as Terraform wrote it. A list and a tuple with the same content aren't the
// same to Terraform, so it has to get back exactly what it sent.
type untyped struct {
	raw   tftypes.Value
	value any
}

type object = map[string]any

const numberPrecision = 512

func isUnknown(value any) bool {
	_, ok := value.(unknown)
	return ok
}

func unwrap(value any) any {
	if wrapped, ok := value.(untyped); ok {
		return wrapped.value
	}
	return value
}

func asObject(value any) object {
	result, _ := unwrap(value).(object)
	return result
}

func asList(value any) []any {
	result, _ := unwrap(value).([]any)
	return result
}

func isEmpty(value any) bool {
	switch value := unwrap(value).(type) {
	case nil:
		return true
	case string:
		return value == ""
	case []any:
		return len(value) == 0
	case object:
		return len(value) == 0
	default:
		return false
	}
}

// isBlank is isEmpty that also looks into objects.
func isBlank(value any) bool {
	if fields, ok := unwrap(value).(object); ok {
		for _, field := range fields {
			if !isBlank(field) {
				return false
			}
		}
		return true
	}
	return isEmpty(value)
}

func hasUnknown(value any) bool {
	switch value := unwrap(value).(type) {
	case unknown:
		return true
	case []any:
		return slices.ContainsFunc(value, hasUnknown)
	case object:
		for _, field := range value {
			if hasUnknown(field) {
				return true
			}
		}
	}
	return false
}

// known replaces everything unknown with null.
func known(value any) any {
	if !hasUnknown(value) {
		return value
	}
	switch value := unwrap(value).(type) {
	case []any:
		result := make([]any, len(value))
		for i, element := range value {
			result[i] = known(element)
		}
		return result
	case object:
		result := object{}
		for name, field := range value {
			result[name] = known(field)
		}
		return result
	default:
		return nil
	}
}

// typeOf is the type an attribute has in Terraform.
func typeOf(t *spec.Type) tftypes.Type {
	if t.IsUntyped() {
		return tftypes.DynamicPseudoType
	}
	switch t.Type {
	case "string":
		return tftypes.String
	case "number", "integer":
		return tftypes.Number
	case "bool":
		return tftypes.Bool
	case "map":
		if t.Element != nil {
			return tftypes.Map{ElementType: typeOf(t.Element)}
		}
		return tftypes.Map{ElementType: tftypes.String}
	case "list":
		return tftypes.List{ElementType: typeOf(t.Element)}
	case "set":
		return tftypes.Set{ElementType: typeOf(t.Element)}
	default:
		return typeOfAttributes(t.Attributes)
	}
}

func typeOfAttributes(attributes map[string]*spec.Attribute) tftypes.Object {
	types := map[string]tftypes.Type{}
	for name, attribute := range attributes {
		types[name] = typeOf(&attribute.Type)
	}
	return tftypes.Object{AttributeTypes: types}
}

// fromTerraform turns the raw value of a whole resource into plain values.
func fromTerraform(attributes map[string]*spec.Attribute, raw tftypes.Value) (object, error) {
	if raw.IsNull() || !raw.IsKnown() {
		return nil, nil
	}

	value, err := decodeRaw(&spec.Type{Type: "object", Attributes: attributes}, raw)
	if err != nil {
		return nil, err
	}
	return value.(object), nil
}

func decodeRaw(t *spec.Type, raw tftypes.Value) (any, error) {
	if !raw.IsKnown() {
		return unknown{}, nil
	}
	if raw.IsNull() {
		return nil, nil
	}

	if t.IsUntyped() {
		value, err := plainValue(raw)
		if err != nil {
			return nil, err
		}
		return untyped{raw: raw, value: value}, nil
	}

	switch t.Type {
	case "list", "set":
		var elements []tftypes.Value
		if err := raw.As(&elements); err != nil {
			return nil, err
		}
		result := make([]any, len(elements))
		for i, element := range elements {
			value, err := decodeRaw(t.Element, element)
			if err != nil {
				return nil, err
			}
			result[i] = value
		}
		return result, nil
	case "object":
		var fields map[string]tftypes.Value
		if err := raw.As(&fields); err != nil {
			return nil, err
		}
		result := object{}
		for name, attribute := range t.Attributes {
			value, err := decodeRaw(&attribute.Type, fields[name])
			if err != nil {
				return nil, err
			}
			result[name] = value
		}
		return result, nil
	case "map":
		if t.Element == nil {
			return plainValue(raw)
		}
		var fields map[string]tftypes.Value
		if err := raw.As(&fields); err != nil {
			return nil, err
		}
		result := object{}
		for name, field := range fields {
			value, err := decodeRaw(t.Element, field)
			if err != nil {
				return nil, err
			}
			result[name] = value
		}
		return result, nil
	default:
		return plainValue(raw)
	}
}

func plainValue(raw tftypes.Value) (any, error) {
	if !raw.IsKnown() {
		return unknown{}, nil
	}
	if raw.IsNull() {
		return nil, nil
	}

	switch rawType := raw.Type(); {
	case rawType.Is(tftypes.String):
		var value string
		err := raw.As(&value)
		return value, err
	case rawType.Is(tftypes.Bool):
		var value bool
		err := raw.As(&value)
		return value, err
	case rawType.Is(tftypes.Number):
		value := new(big.Float)
		err := raw.As(&value)
		return value, err
	case rawType.Is(tftypes.List{}), rawType.Is(tftypes.Set{}), rawType.Is(tftypes.Tuple{}):
		var elements []tftypes.Value
		if err := raw.As(&elements); err != nil {
			return nil, err
		}
		result := make([]any, len(elements))
		for i, element := range elements {
			value, err := plainValue(element)
			if err != nil {
				return nil, err
			}
			result[i] = value
		}
		return result, nil
	case rawType.Is(tftypes.Map{}), rawType.Is(tftypes.Object{}):
		var fields map[string]tftypes.Value
		if err := raw.As(&fields); err != nil {
			return nil, err
		}
		result := object{}
		for name, field := range fields {
			value, err := plainValue(field)
			if err != nil {
				return nil, err
			}
			result[name] = value
		}
		return result, nil
	default:
		return nil, fmt.Errorf("values of the type %s aren't supported", rawType)
	}
}

// toTerraform is the opposite of fromTerraform.
func toTerraform(attributes map[string]*spec.Attribute, value object) tftypes.Value {
	return encodeRaw(&spec.Type{Type: "object", Attributes: attributes}, value)
}

func encodeRaw(t *spec.Type, value any) tftypes.Value {
	rawType := typeOf(t)

	switch value := value.(type) {
	case nil:
		return tftypes.NewValue(rawType, nil)
	case unknown:
		return tftypes.NewValue(rawType, tftypes.UnknownValue)
	case untyped:
		return value.raw
	}
	if t.IsUntyped() {
		return inferRaw(value)
	}

	switch t.Type {
	case "list", "set":
		elements := []tftypes.Value{}
		for _, element := range asList(value) {
			elements = append(elements, encodeRaw(t.Element, element))
		}
		return tftypes.NewValue(rawType, elements)
	case "map":
		fields := map[string]tftypes.Value{}
		for name, field := range asObject(value) {
			fields[name] = encodeRaw(elementOf(t), field)
		}
		return tftypes.NewValue(rawType, fields)
	case "object":
		fields := map[string]tftypes.Value{}
		for name, attribute := range t.Attributes {
			fields[name] = encodeRaw(&attribute.Type, asObject(value)[name])
		}
		return tftypes.NewValue(rawType, fields)
	default:
		return tftypes.NewValue(rawType, value)
	}
}

// elementOf is the type of the values in a map or list.
func elementOf(t *spec.Type) *spec.Type {
	if t.Element == nil {
		return &spec.Type{Type: "string"}
	}
	return t.Element
}

// inferRaw writes a value the way Terraform reads a literal: tuples and objects.
func inferRaw(value any) tftypes.Value {
	switch value := value.(type) {
	case nil:
		return tftypes.NewValue(tftypes.DynamicPseudoType, nil)
	case unknown:
		return tftypes.NewValue(tftypes.DynamicPseudoType, tftypes.UnknownValue)
	case untyped:
		return value.raw
	case string:
		return tftypes.NewValue(tftypes.String, value)
	case bool:
		return tftypes.NewValue(tftypes.Bool, value)
	case *big.Float:
		return tftypes.NewValue(tftypes.Number, value)
	case []any:
		types, elements := []tftypes.Type{}, []tftypes.Value{}
		for _, element := range value {
			raw := inferRaw(element)
			types = append(types, raw.Type())
			elements = append(elements, raw)
		}
		return tftypes.NewValue(tftypes.Tuple{ElementTypes: types}, elements)
	case object:
		types, fields := map[string]tftypes.Type{}, map[string]tftypes.Value{}
		for name, field := range value {
			if field == nil {
				continue
			}
			raw := inferRaw(field)
			types[name] = raw.Type()
			fields[name] = raw
		}
		return tftypes.NewValue(tftypes.Object{AttributeTypes: types}, fields)
	default:
		panic(fmt.Sprintf("unexpected value of type %T", value))
	}
}

// fromJSON turns any JSON into plain values.
func fromJSON(value any) any {
	switch value := value.(type) {
	case json.Number:
		number, _, err := big.ParseFloat(value.String(), 10, numberPrecision, big.ToNearestEven)
		if err != nil {
			return value.String()
		}
		return number
	case []any:
		result := make([]any, len(value))
		for i, element := range value {
			result[i] = fromJSON(element)
		}
		return result
	case object:
		result := object{}
		for name, field := range value {
			result[name] = fromJSON(field)
		}
		return result
	default:
		return value
	}
}

func parseJSON(data json.RawMessage) any {
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil {
		return nil
	}
	return fromJSON(value)
}

// toJSON leaves out what is null or unknown.
func toJSON(value any) any {
	switch value := unwrap(value).(type) {
	case *big.Float:
		return json.Number(formatNumber(value))
	case []any:
		result := make([]any, len(value))
		for i, element := range value {
			result[i] = toJSON(element)
		}
		return result
	case object:
		result := object{}
		for name, field := range value {
			if field != nil && !isUnknown(field) {
				result[name] = toJSON(field)
			}
		}
		return result
	case unknown:
		return nil
	default:
		return value
	}
}

func formatNumber(value *big.Float) string {
	if value.IsInt() {
		return value.Text('f', 0)
	}
	return value.Text('g', -1)
}

// comparer compares two values of the same type.
type comparer struct {
	// ignoreUnknown: something unknown on the left side equals everything.
	ignoreUnknown bool
}

// equal takes nil for `t` where the shape is unknown. A missing key equals null.
func (c comparer) equal(t *spec.Type, a, b any) bool {
	a, b = unwrap(a), unwrap(b)
	if isUnknown(a) {
		return c.ignoreUnknown || isUnknown(b)
	}

	switch a := a.(type) {
	case *big.Float:
		b, ok := b.(*big.Float)
		return ok && a.Cmp(b) == 0
	case []any:
		b, ok := b.([]any)
		if !ok || len(a) != len(b) {
			return false
		}
		var element *spec.Type
		if t != nil {
			element = t.Element
		}
		if t != nil && t.Type == "set" {
			return c.sameElements(element, a, b)
		}
		for i := range a {
			if !c.equal(element, a[i], b[i]) {
				return false
			}
		}
		return true
	case object:
		b, ok := b.(object)
		if !ok {
			return false
		}
		for name := range b {
			if _, both := a[name]; !both && b[name] != nil {
				return false
			}
		}
		for name := range a {
			var field *spec.Type
			if t != nil && t.Attributes[name] != nil {
				field = &t.Attributes[name].Type
				if t.Attributes[name].Codec == spec.CodecJSON && sameJSON(a[name], b[name]) {
					continue
				}
			} else if t != nil {
				field = t.Element
			}
			if !c.equal(field, a[name], b[name]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

func (c comparer) sameElements(element *spec.Type, a, b []any) bool {
	rest := slices.Clone(b)
	for _, wanted := range a {
		index := slices.IndexFunc(rest, func(other any) bool { return c.equal(element, wanted, other) })
		if index < 0 {
			return false
		}
		rest = slices.Delete(rest, index, index+1)
	}
	return true
}

// sameJSON compares two texts by the JSON in them.
func sameJSON(a, b any) bool {
	first, isText := a.(string)
	second, wasText := b.(string)
	if !isText || !wasText || !json.Valid([]byte(first)) || !json.Valid([]byte(second)) {
		return false
	}
	return equal(nil, parseJSON([]byte(first)), parseJSON([]byte(second)))
}

func equal(t *spec.Type, a, b any) bool { return comparer{}.equal(t, a, b) }

// fits says that `actual` is what was planned, whatever the unknown parts of the plan became.
func fits(t *spec.Type, planned, actual any) bool {
	return comparer{ignoreUnknown: true}.equal(t, planned, actual)
}

// resolve reads a path like `members[].magic_mcp_server.id` from a response.
func resolve(value any, path string) any {
	if path == "" {
		return value
	}

	first, rest, _ := strings.Cut(path, ".")
	name, isList := strings.CutSuffix(first, "[]")
	fields, ok := value.(object)
	if !ok {
		return nil
	}

	next := fields[name]
	if !isList {
		if next == nil {
			return nil
		}
		return resolve(next, rest)
	}

	elements, ok := next.([]any)
	if !ok {
		return nil
	}
	result := []any{}
	for _, element := range elements {
		found := resolve(element, rest)
		if found == nil {
			continue
		}
		if inner, nested := found.([]any); nested && strings.Contains(rest, "[]") {
			result = append(result, inner...)
			continue
		}
		result = append(result, found)
	}
	return result
}

func isNumber(value any, whole bool) bool {
	number, ok := value.(*big.Float)
	return ok && (!whole || number.IsInt())
}
