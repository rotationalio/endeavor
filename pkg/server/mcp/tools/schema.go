package tools

import (
	"encoding"
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/ulid"
)

// ulidPattern matches a ULID string. The first character is 0-7 to avoid
// 128-bit overflow, which ulid.Parse rejects.
const ulidPattern = "^[0-7][0-9A-HJKMNP-TV-Za-hjkmnp-tv-z]{25}$"

// schemaTypes returns schema overrides for t and the types reachable from it.
// Reflection would advertise self-marshaling types as byte arrays or integers.
func schemaTypes(t reflect.Type) map[reflect.Type]*jsonschema.Schema {
	ulidSchema := func(nullable bool) *jsonschema.Schema {
		s := &jsonschema.Schema{
			Type:        "string",
			Pattern:     ulidPattern,
			Description: "A ULID string, e.g. 01ARZ3NDEKTSV4RRFFQ69G5FAV.",
		}
		if nullable {
			s.Type = ""
			s.Types = []string{"string", "null"}
		}
		return s
	}

	// Explicit entries take precedence over detected ones.
	out := map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[ulid.ULID]():     ulidSchema(false),
		reflect.TypeFor[ulid.NullULID](): ulidSchema(true),

		reflect.TypeFor[api.NestedJSON](): {Description: "Any JSON value, e.g. an object."},

		// Modality is a name or an array of names.
		reflect.TypeFor[modality.Modality](): {AnyOf: []*jsonschema.Schema{
			{Type: "string"},
			{Type: "array", Items: &jsonschema.Schema{Type: "string"}},
		}},
	}

	walkTypes(t, map[reflect.Type]bool{}, func(t reflect.Type) {
		if _, ok := out[t]; ok {
			return
		}
		if s := wireSchema(t); s != nil {
			out[t] = s
		}
	})
	return out
}

// wireSchema describes a non-struct type that marshals itself, such as an enum
// or json.RawMessage, or returns nil if reflection already describes it.
func wireSchema(t reflect.Type) *jsonschema.Schema {
	switch {
	case t.Kind() == reflect.Struct:
		return nil
	case marshals[encoding.TextMarshaler](t):
		return &jsonschema.Schema{Type: "string", Description: "Value as a string."}
	case marshals[json.Marshaler](t):
		return &jsonschema.Schema{Description: "Any JSON value."}
	}
	return nil
}

func marshals[I any](t reflect.Type) bool {
	iface := reflect.TypeFor[I]()
	return t.Implements(iface) || reflect.PointerTo(t).Implements(iface)
}

// walkTypes calls visit once for t and each type reachable through its fields and elements.
func walkTypes(t reflect.Type, seen map[reflect.Type]bool, visit func(reflect.Type)) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if seen[t] {
		return
	}
	seen[t] = true
	visit(t)

	switch t.Kind() {
	case reflect.Struct:
		for i := range t.NumField() {
			if f := t.Field(i); f.IsExported() || f.Anonymous {
				walkTypes(f.Type, seen, visit)
			}
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		walkTypes(t.Elem(), seen, visit)
	}
}

// rejectIntegerArrays panics if a schema advertises an integer array, which is
// how reflection describes byte arrays that no client should send.
func rejectIntegerArrays(path string, node any) {
	switch n := node.(type) {
	case map[string]any:
		if items, ok := n["items"].(map[string]any); ok && hasType(n["type"], "array") && hasType(items["type"], "integer") {
			panic(errors.Fmt("MCP input schema advertises an integer array at %q; give its Go type a wire schema", path))
		}
		for k, v := range n {
			rejectIntegerArrays(path+"/"+k, v)
		}
	case []any:
		for _, v := range n {
			rejectIntegerArrays(path, v)
		}
	}
}

func hasType(v any, name string) bool {
	switch t := v.(type) {
	case string:
		return t == name
	case []any:
		return slices.Contains(t, any(name))
	}
	return false
}

// Infers and encodes a JSON schema from type T, or panics. Only use
// it for adding tools package schema constants that will be encountered during
// development testing.
func inferInputSchemaOrPanic[T any]() json.RawMessage {
	schema, err := jsonschema.For[T](&jsonschema.ForOptions{TypeSchemas: schemaTypes(reflect.TypeFor[T]())})
	if err != nil {
		panic(errors.Fmt("infer MCP input schema: %w", err))
	}
	encoded, err := json.Marshal(schema)
	if err != nil {
		panic(errors.Fmt("marshal MCP input schema: %w", err))
	}

	var decoded any
	if err = json.Unmarshal(encoded, &decoded); err != nil {
		panic(errors.Fmt("decode MCP input schema: %w", err))
	}
	rejectIntegerArrays("", decoded)
	return encoded
}

// Removes fields that are accepted by another API surface but not MCP.
func omitInputSchemaProperties(encoded json.RawMessage, names ...string) json.RawMessage {
	var schema jsonschema.Schema
	if err := json.Unmarshal(encoded, &schema); err != nil {
		panic(errors.Fmt("decode MCP input schema for filtering: %w", err))
	}
	for _, name := range names {
		delete(schema.Properties, name)
		schema.Required = slices.DeleteFunc(schema.Required, func(required string) bool {
			return required == name
		})
	}
	filtered, err := json.Marshal(schema)
	if err != nil {
		panic(errors.Fmt("encode filtered MCP input schema: %w", err))
	}
	return filtered
}

// Limits a tool input schema to at most one of the named properties.
func allowAtMostOneInputSchemaProperties(encoded json.RawMessage, names ...string) json.RawMessage {
	var schema jsonschema.Schema
	if err := json.Unmarshal(encoded, &schema); err != nil {
		panic(errors.Fmt("decode MCP input schema for constraint: %w", err))
	}
	schema.Description = "At most one of these optional properties may be provided: " + strings.Join(names, ", ") + "."
	for i, name := range names {
		for _, other := range names[i+1:] {
			schema.AllOf = append(schema.AllOf, &jsonschema.Schema{
				Not: &jsonschema.Schema{Required: []string{name, other}},
			})
		}
	}
	constrained, err := json.Marshal(schema)
	if err != nil {
		panic(errors.Fmt("encode constrained MCP input schema: %w", err))
	}
	return constrained
}
