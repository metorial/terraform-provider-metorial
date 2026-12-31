package runtime

import (
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	dataschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

func isSensitive(attribute *spec.Attribute) bool {
	return attribute.Sensitive || (attribute.IsUntyped() && hasSensitive(&attribute.Type))
}

// hasSensitive matters for untyped values: Terraform can only hide them as a whole.
func hasSensitive(t *spec.Type) bool {
	if t == nil {
		return false
	}
	for _, attribute := range t.Attributes {
		if attribute.Sensitive || hasSensitive(&attribute.Type) {
			return true
		}
	}
	return hasSensitive(t.Element)
}

func elementType(t *spec.Type) attr.Type {
	switch t.Type {
	case "string":
		return types.StringType
	case "number":
		return types.NumberType
	case "integer":
		return types.Int64Type
	case "bool":
		return types.BoolType
	case "map":
		return types.MapType{ElemType: elementType(elementOf(t))}
	case "list":
		return types.ListType{ElemType: elementType(t.Element)}
	case "set":
		return types.SetType{ElemType: elementType(t.Element)}
	default:
		fields := map[string]attr.Type{}
		for name, attribute := range t.Attributes {
			fields[name] = elementType(&attribute.Type)
		}
		return types.ObjectType{AttrTypes: fields}
	}
}

func resourceAttributes(all attributes) map[string]schema.Attribute {
	result := map[string]schema.Attribute{}
	for name, attribute := range all {
		result[name] = resourceAttribute(attribute)
	}
	return result
}

func resourceAttribute(a *spec.Attribute) schema.Attribute {
	required := a.Mode == spec.Required
	optional := a.Mode == spec.Optional || a.Mode == spec.OptionalComputed
	// A default is a value that the provider picks, so Terraform has to allow it.
	computed := a.Mode == spec.Computed || a.Mode == spec.OptionalComputed || len(a.Default) > 0
	sensitive, writeOnly := isSensitive(a), a.WriteOnly != nil
	text := descriptionOf(a)

	if a.IsUntyped() {
		return schema.DynamicAttribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
		}
	}

	switch a.Type.Type {
	case "string":
		return schema.StringAttribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
		}
	case "number":
		return schema.NumberAttribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
		}
	case "integer":
		return schema.Int64Attribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
		}
	case "bool":
		return schema.BoolAttribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
		}
	case "map":
		if a.Element != nil {
			return schema.MapNestedAttribute{
				NestedObject: schema.NestedAttributeObject{Attributes: resourceAttributes(a.Element.Attributes)},
				Required:     required, Optional: optional, Computed: computed,
				Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
			}
		}
		return schema.MapAttribute{
			ElementType: types.StringType,
			Required:    required, Optional: optional, Computed: computed,
			Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
		}
	case "object":
		return schema.SingleNestedAttribute{
			Attributes: resourceAttributes(a.Attributes),
			Required:   required, Optional: optional, Computed: computed,
			Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
		}
	}

	if a.Element.Type == "object" {
		nested := schema.NestedAttributeObject{Attributes: resourceAttributes(a.Element.Attributes)}
		if a.Type.Type == "set" {
			return schema.SetNestedAttribute{
				NestedObject: nested,
				Required:     required, Optional: optional, Computed: computed,
				Sensitive: sensitive, MarkdownDescription: text,
			}
		}
		return schema.ListNestedAttribute{
			NestedObject: nested,
			Required:     required, Optional: optional, Computed: computed,
			Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
		}
	}

	if a.Type.Type == "set" {
		return schema.SetAttribute{
			ElementType: elementType(a.Element),
			Required:    required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	}
	return schema.ListAttribute{
		ElementType: elementType(a.Element),
		Required:    required, Optional: optional, Computed: computed,
		Sensitive: sensitive, WriteOnly: writeOnly, MarkdownDescription: text,
	}
}

func dataAttributes(all attributes) map[string]dataschema.Attribute {
	result := map[string]dataschema.Attribute{}
	for name, attribute := range all {
		result[name] = dataAttribute(attribute)
	}
	return result
}

func dataAttribute(a *spec.Attribute) dataschema.Attribute {
	required := a.Mode == spec.Required
	optional := a.Mode == spec.Optional || a.Mode == spec.OptionalComputed
	computed := a.Mode == spec.Computed || a.Mode == spec.OptionalComputed
	sensitive := isSensitive(a)
	text := descriptionOf(a)

	if a.IsUntyped() {
		return dataschema.DynamicAttribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	}

	switch a.Type.Type {
	case "string":
		return dataschema.StringAttribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	case "number":
		return dataschema.NumberAttribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	case "integer":
		return dataschema.Int64Attribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	case "bool":
		return dataschema.BoolAttribute{
			Required: required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	case "map":
		if a.Element != nil {
			return dataschema.MapNestedAttribute{
				NestedObject: dataschema.NestedAttributeObject{Attributes: dataAttributes(a.Element.Attributes)},
				Required:     required, Optional: optional, Computed: computed,
				Sensitive: sensitive, MarkdownDescription: text,
			}
		}
		return dataschema.MapAttribute{
			ElementType: types.StringType,
			Required:    required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	case "object":
		return dataschema.SingleNestedAttribute{
			Attributes: dataAttributes(a.Attributes),
			Required:   required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	}

	if a.Element.Type == "object" {
		nested := dataschema.NestedAttributeObject{Attributes: dataAttributes(a.Element.Attributes)}
		if a.Type.Type == "set" {
			return dataschema.SetNestedAttribute{
				NestedObject: nested,
				Required:     required, Optional: optional, Computed: computed,
				Sensitive: sensitive, MarkdownDescription: text,
			}
		}
		return dataschema.ListNestedAttribute{
			NestedObject: nested,
			Required:     required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	}

	if a.Type.Type == "set" {
		return dataschema.SetAttribute{
			ElementType: elementType(a.Element),
			Required:    required, Optional: optional, Computed: computed,
			Sensitive: sensitive, MarkdownDescription: text,
		}
	}
	return dataschema.ListAttribute{
		ElementType: elementType(a.Element),
		Required:    required, Optional: optional, Computed: computed,
		Sensitive: sensitive, MarkdownDescription: text,
	}
}

func descriptionOf(a *spec.Attribute) string {
	text := a.Description
	if len(a.Enum) > 0 && !slices.ContainsFunc(a.Enum, func(value string) bool { return containsQuoted(text, value) }) {
		text = appendSentence(text, "One of "+quote(a.Enum)+".")
	}
	if a.WriteOnly != nil {
		text = appendSentence(text, "Never stored in the state. Raise `"+lastName(a.WriteOnly.Version)+"` to send a new value.")
	}
	return text
}
