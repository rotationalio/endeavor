package tools

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/ulid"
)

func TestCreateExperimentSchemaTypes(t *testing.T) {
	var schema jsonschema.Schema
	require.NoError(t, json.Unmarshal(inferInputSchemaOrPanic[api.ExperimentCreate](), &schema))

	require.Equal(t, "string", schema.Properties["model_id"].Type)
	require.Equal(t, "object", schema.Properties["parameters"].Type)
}

func TestCreateExperimentSchemaMatchesDecoder(t *testing.T) {
	modelID := ulid.Make()
	payload := map[string]any{
		"task_id":         ulid.Make().String(),
		"name":            "exp",
		"input_modality":  "text",
		"output_modality": "text",
		"renderer":        "go",
		"prompts":         []any{map[string]any{"index": 0, "role": "system", "template": "hi"}},
		"model_id":        modelID.String(),
		"parameters":      map[string]any{"max_tokens": 4096},
	}
	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	// The payload must satisfy the advertised schema...
	var schema jsonschema.Schema
	require.NoError(t, json.Unmarshal(inferInputSchemaOrPanic[api.ExperimentCreate](), &schema))
	resolved, err := schema.Resolve(nil)
	require.NoError(t, err)
	var instance map[string]any
	require.NoError(t, json.Unmarshal(raw, &instance))
	require.NoError(t, resolved.Validate(instance))

	// ...and decode into the same values the server uses.
	in, err := decodeInput[api.ExperimentCreate](raw)
	require.NoError(t, err)
	require.Equal(t, modelID, in.ModelID)
	require.JSONEq(t, `{"max_tokens":4096}`, string(in.Parameters))
}

func TestSchemaHash(t *testing.T) {
	a := json.RawMessage(`{"type":"object","properties":{"a":{"type":"string"},"b":{"type":"integer"}}}`)

	// Stable across calls and independent of whitespace and key order.
	reordered := json.RawMessage(`{
		"properties": {"b": {"type": "integer"}, "a": {"type": "string"}},
		"type": "object"
	}`)
	require.Equal(t, SchemaHash(a), SchemaHash(a))
	require.Equal(t, SchemaHash(a), SchemaHash(reordered))
	require.Len(t, SchemaHash(a), 16)

	// Changes when the schema changes.
	changed := json.RawMessage(`{"type":"object","properties":{"a":{"type":"integer"},"b":{"type":"integer"}}}`)
	require.NotEqual(t, SchemaHash(a), SchemaHash(changed))

	// The tool method hashes its input schema, deterministically.
	tool := CreateExperimentTool(nil)
	require.Equal(t, SchemaHash(tool.InputSchema), tool.SchemaHash())
	require.Equal(t, tool.SchemaHash(), CreateExperimentTool(nil).SchemaHash())
}

// TestULIDSchemaPatternMatchesParseStrict checks the ULID pattern accepts exactly
// what ulid.ParseStrict accepts.
func TestULIDSchemaPatternMatchesParseStrict(t *testing.T) {
	schema := typeSchemas()[reflect.TypeFor[ulid.ULID]()]
	require.NotNil(t, schema)
	pattern := regexp.MustCompile(schema.Pattern)

	agree := func(t *testing.T, s string) {
		t.Helper()
		_, err := ulid.ParseStrict(s)
		require.Equal(t, err == nil, pattern.MatchString(s),
			"pattern and ulid.ParseStrict disagree on %q (ParseStrict error: %v)", s, err)
	}

	valid := ulid.Make().String()
	for _, s := range []string{
		valid,
		strings.ToLower(valid),
		strings.Repeat("0", 26),
		"7" + strings.Repeat("Z", 25),
		"7" + strings.Repeat("z", 25),
	} {
		_, err := ulid.ParseStrict(s)
		require.NoError(t, err, "expected %q to be a valid ULID", s)
		agree(t, s)
	}

	// Length: empty, too short, too long.
	for _, s := range []string{"", valid[:25], valid + "0"} {
		agree(t, s)
	}

	// Every byte value in the first and last positions.
	for b := 0; b < 256; b++ {
		agree(t, string([]byte{byte(b)})+valid[1:])
		agree(t, valid[:25]+string([]byte{byte(b)}))
	}
}
