package tools

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/ulid"
)

// Infers and encodes a JSON schema from type T, or panics. Only use
// it for adding tools package schema constants that will be encountered during
// development testing.
func inferInputSchemaOrPanic[T any]() json.RawMessage {
	schema, err := jsonschema.For[T](&jsonschema.ForOptions{TypeSchemas: typeSchemas()})
	if err != nil {
		panic(errors.Fmt("infer MCP input schema: %w", err))
	}
	encoded, err := json.Marshal(schema)
	if err != nil {
		panic(errors.Fmt("marshal MCP input schema: %w", err))
	}
	return encoded
}

// SchemaHash returns a short, stable hash of a JSON schema, canonicalized first
// so formatting does not change it.
func SchemaHash(schema json.RawMessage) string {
	canonical := []byte(schema)
	var decoded any
	if err := json.Unmarshal(schema, &decoded); err == nil {
		if encoded, err := json.Marshal(decoded); err == nil {
			canonical = encoded
		}
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:])[:16]
}

// typeSchemas overrides reflected schemas where the JSON wire format differs
// from the Go type.
func typeSchemas() map[reflect.Type]*jsonschema.Schema {
	return map[reflect.Type]*jsonschema.Schema{
		// ulid.ULID is a [16]byte but encodes as a 26 character string; the
		// pattern mirrors ulid.ParseStrict.
		reflect.TypeFor[ulid.ULID](): {
			Type:        "string",
			Pattern:     "^[0-7][0-9A-HJKMNP-TV-Za-hjkmnp-tv-z]{25}$",
			Description: "A ULID encoded as a 26 character string.",
		},
		// modality.Modality is a bitmask that decodes from a string or string array.
		reflect.TypeFor[modality.Modality](): {
			Description: "One or more modalities, as a string or an array of strings, e.g. \"text\" or [\"text\",\"image\"].",
			OneOf: []*jsonschema.Schema{
				{Type: "string"},
				{Type: "array", Items: &jsonschema.Schema{Type: "string"}},
			},
		},
		// render.Type is a uint8 enum that decodes from its name.
		reflect.TypeFor[render.Type](): {
			Type:        "string",
			Description: "Renderer name, e.g. sprintf, jinja, go.",
		},
		// prompts.Role is a uint8 enum that decodes from its name.
		reflect.TypeFor[prompts.Role](): {
			Type:        "string",
			Description: "Message role, e.g. system, user, assistant, tool, developer.",
		},
		// resource.Resource is a uint8 enum that decodes from its name.
		reflect.TypeFor[resource.Resource](): {
			Type:        "string",
			Description: "Resource name, e.g. integration_tool, integration_prompt, integration_resource.",
		},
		// api.NestedJSON is a raw JSON wrapper; parameters are a JSON object.
		reflect.TypeFor[api.NestedJSON](): {
			Type:        "object",
			Description: "A JSON object.",
		},
	}
}
