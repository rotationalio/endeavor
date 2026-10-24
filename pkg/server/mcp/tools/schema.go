package tools

import (
	"encoding/json"

	"github.com/google/jsonschema-go/jsonschema"
	"go.rtnl.ai/endeavor/pkg/errors"
)

// Infers and encodes a JSON schema from type T, or panics. Only use
// it for adding tools package schema constants that will be encountered during
// development testing.
func inferInputSchemaOrPanic[T any]() json.RawMessage {
	schema, err := jsonschema.For[T](nil)
	if err != nil {
		panic(errors.Fmt("infer MCP input schema: %w", err))
	}
	encoded, err := json.Marshal(schema)
	if err != nil {
		panic(errors.Fmt("marshal MCP input schema: %w", err))
	}
	return encoded
}
