package runtime

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

type attributes = map[string]*spec.Attribute

// findAttribute returns the attribute at a dotted path and the attributes around it.
func findAttribute(all attributes, dotted string) (*spec.Attribute, attributes) {
	siblings := all
	names := strings.Split(dotted, ".")
	for i, name := range names {
		attribute := siblings[name]
		if attribute == nil {
			return nil, nil
		}
		if i == len(names)-1 {
			return attribute, siblings
		}
		siblings = attribute.Attributes
	}
	return nil, nil
}

func getPath(value object, dotted string) any {
	var current any = value
	for _, name := range strings.Split(dotted, ".") {
		if isUnknown(unwrap(current)) {
			return unknown{}
		}
		current = asObject(current)[name]
	}
	return current
}

// copyPath takes one attribute over from another value. Objects around it are made on the way.
func copyPath(target object, source object, dotted string) {
	first, rest, nested := strings.Cut(dotted, ".")
	value := source[first]
	if isUnknown(value) {
		return
	}
	if !nested || value == nil || asObject(value) == nil {
		target[first] = known(value)
		return
	}

	inner := object{}
	for name, field := range asObject(target[first]) {
		inner[name] = field
	}
	copyPath(inner, asObject(value), rest)
	target[first] = inner
}

// sibling is the path of another attribute in the same object.
func sibling(dotted, name string) string {
	if i := strings.LastIndex(dotted, "."); i >= 0 {
		return dotted[:i+1] + name
	}
	return name
}

func parentOf(dotted string) string {
	if i := strings.LastIndex(dotted, "."); i >= 0 {
		return dotted[:i]
	}
	return ""
}

func joinPath(parts ...string) string {
	filled := []string{}
	for _, part := range parts {
		if part != "" {
			filled = append(filled, part)
		}
	}
	return strings.Join(filled, ".")
}

// sourceHashOf finds the attribute with the hash of a folder.
func sourceHashOf(siblings attributes) string {
	for _, name := range spec.SortedKeys(siblings) {
		if siblings[name].Codec == spec.CodecSourceHash {
			return name
		}
	}
	return ""
}

func sourceDirOf(siblings attributes) string {
	for _, name := range spec.SortedKeys(siblings) {
		if siblings[name].Codec == spec.CodecSourceDir {
			return name
		}
	}
	return ""
}

// diagnosticPath turns `flow.audiences.0.name` into the path Terraform shows. It ends where
// Terraform has no types any more, or at a set, whose elements can't be named by an index.
func diagnosticPath(all attributes, dotted string) path.Path {
	result := path.Empty()
	current := &spec.Type{Type: "object", Attributes: all}

	for _, name := range strings.Split(dotted, ".") {
		if current.IsUntyped() {
			return result
		}
		switch current.Type {
		case "object":
			attribute := current.Attributes[name]
			if attribute == nil {
				return result
			}
			result = result.AtName(name)
			current = &attribute.Type
		case "list":
			index, err := strconv.Atoi(name)
			if err != nil {
				return result
			}
			result = result.AtListIndex(index)
			current = current.Element
		case "map":
			result = result.AtMapKey(name)
			if current.Element == nil {
				return result
			}
			current = current.Element
		default:
			return result
		}
	}
	return result
}

func quote(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = "`" + name + "`"
	}
	return strings.Join(quoted, ", ")
}

func quoteGroups(groups [][]string) string {
	parts := make([]string, len(groups))
	for i, group := range groups {
		parts[i] = strings.ReplaceAll(quote(group), ", ", " with ")
	}
	return strings.Join(parts, ", ")
}

func describe(value any) string {
	switch value := unwrap(value).(type) {
	case nil:
		return "nothing"
	case string:
		return strconv.Quote(value)
	default:
		return fmt.Sprintf("%v", toJSON(value))
	}
}

func containsQuoted(text, value string) bool {
	return strings.Contains(text, "`"+value+"`")
}

func appendSentence(text, sentence string) string {
	if text == "" {
		return sentence
	}
	return text + " " + sentence
}

func lastName(dotted string) string {
	return dotted[strings.LastIndex(dotted, ".")+1:]
}
