package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
)

func allSchemaTools() []Tool {
	var st *store.Store
	return []Tool{
		CreateAgentTool(st), ListAgentsTool(st), UpdateAgentTool(st),
		ListModelsTool(st),
		CreateExperimentTool(st), GetExperimentTool(st), ListExperimentsTool(st),
		GetGenerationTool(st), ListGenerationsTool(st),
		UpdateExperimentTestCasesTool(st), RunExperimentTool(st), CloneExperimentTool(st),
		CompareExperimentsTool(st), StatusTool(st), ListReleasesTool(st), GetReleaseTool(st),
		CreateReleaseTool(st), CreateTaskTool(st), UpdateTaskTool(st), ListTasksTool(st),
		CreateTestCaseTool(st), ListTestCasesTool(st),
	}
}

// walkSchema visits every nested subschema with its path.
func walkSchema(path string, node any, visit func(path string, schema map[string]any)) {
	switch n := node.(type) {
	case map[string]any:
		visit(path, n)
		for k, v := range n {
			walkSchema(path+"/"+k, v, visit)
		}
	case []any:
		for _, v := range n {
			walkSchema(path+"/[]", v, visit)
		}
	}
}

func decodeSchema(t *testing.T, tool Tool) map[string]any {
	t.Helper()
	var schema map[string]any
	require.NoError(t, json.Unmarshal(tool.InputSchema, &schema))
	return schema
}

// descend returns a property subschema, or the array items when step is "[]".
func descend(t *testing.T, node map[string]any, step string) map[string]any {
	t.Helper()
	var next any
	if step == "[]" {
		next = node["items"]
	} else {
		props, _ := node["properties"].(map[string]any)
		require.Contains(t, props, step)
		next = props[step]
	}
	out, ok := next.(map[string]any)
	require.True(t, ok, "step %q is not an object schema", step)
	return out
}

// Checks no tool input is advertised as a byte array.
func TestInputSchemasHaveNoByteArrays(t *testing.T) {
	for _, tool := range allSchemaTools() {
		t.Run(string(tool.Name), func(t *testing.T) {
			walkSchema("", decodeSchema(t, tool), func(path string, s map[string]any) {
				if s["type"] != "array" {
					return
				}
				items, _ := s["items"].(map[string]any)
				require.NotEqual(t, "integer", items["type"], "%s advertises an integer array", path)
				require.Nil(t, s["maxItems"], "%s advertises a fixed-size array", path)
			})
		})
	}
}

// testEnum is an integer that marshals as text, like the repository's enums.
type testEnum uint8

func (testEnum) MarshalText() ([]byte, error) { return []byte("x"), nil }
func (*testEnum) UnmarshalText([]byte) error  { return nil }

// Checks self-marshaling types are detected without a hand-written entry.
func TestSchemaDetectsSelfMarshalingTypes(t *testing.T) {
	type input struct {
		Mode  testEnum        `json:"mode"`
		Modes []testEnum      `json:"modes"`
		Raw   json.RawMessage `json:"raw"`
	}
	var schema map[string]any
	require.NoError(t, json.Unmarshal(inferInputSchemaOrPanic[input](), &schema))
	props := schema["properties"].(map[string]any)

	require.Equal(t, "string", props["mode"].(map[string]any)["type"])
	require.Equal(t, "string", props["modes"].(map[string]any)["items"].(map[string]any)["type"])
	require.NotContains(t, props["raw"], "type")
}

// Checks inference panics instead of advertising a byte array.
func TestSchemaRejectsIntegerArrays(t *testing.T) {
	type bytesInput struct {
		Data [4]byte `json:"data"`
	}
	type sliceInput struct {
		Data []byte `json:"data"`
	}
	require.Panics(t, func() { inferInputSchemaOrPanic[bytesInput]() })
	require.Panics(t, func() { inferInputSchemaOrPanic[sliceInput]() })
}

// Checks ULID inputs are advertised as strings.
func TestInputSchemasAdvertiseULIDStrings(t *testing.T) {
	cases := []struct {
		tool Tool
		path []string // property path; "[]" descends into array items
	}{
		{CreateExperimentTool(nil), []string{"model_id"}},
		{CreateExperimentTool(nil), []string{"capabilities", "[]", "id"}},
		{CreateAgentTool(nil), []string{"bao", "sponsor", "user_id"}},
		{UpdateAgentTool(nil), []string{"agent", "bao", "sponsor", "user_id"}},
		{ListExperimentsTool(nil), []string{"query", "agent_ids", "[]"}},
		{ListExperimentsTool(nil), []string{"query", "task_ids", "[]"}},
		{CompareExperimentsTool(nil), []string{"experiment_id"}},
		{CompareExperimentsTool(nil), []string{"compare_experiment_id"}},
		{UpdateExperimentTestCasesTool(nil), []string{"experiment_id"}},
		{UpdateExperimentTestCasesTool(nil), []string{"test_case_versions", "test_case_version_ids", "[]"}},
	}
	for _, tc := range cases {
		node := decodeSchema(t, tc.tool)
		for _, step := range tc.path {
			node = descend(t, node, step)
		}
		require.Contains(t, []any{"string", nil}, node["type"], "%s %v", tc.tool.Name, tc.path)
		require.Equal(t, ulidPattern, node["pattern"], "%s %v", tc.tool.Name, tc.path)
	}
}

// Checks the generation list schema allows at most one parent filter.
func TestListGenerationsSchemaAllowsAtMostOneParent(t *testing.T) {

	var schema jsonschema.Schema
	require.NoError(t, json.Unmarshal(ListGenerationsTool(nil).InputSchema, &schema))
	resolved, err := schema.Resolve(nil)
	require.NoError(t, err)

	experimentID, releaseID := ulid.Make().String(), ulid.Make().String()
	cases := []struct {
		name      string
		input     map[string]any
		wantValid bool
	}{
		{
			name:      "experiment",
			input:     map[string]any{"experiment_id": experimentID},
			wantValid: true,
		},
		{
			name:      "release",
			input:     map[string]any{"release_id": releaseID},
			wantValid: true,
		},
		{
			name:      "neither",
			input:     map[string]any{},
			wantValid: true,
		},
		{
			name:      "both",
			input:     map[string]any{"experiment_id": experimentID, "release_id": releaseID},
			wantValid: false,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			err := resolved.Validate(&test.input)
			if test.wantValid {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
		})
	}
}

// Confirms the at-most-one constraint excludes every pair in a larger field set.
func TestAtMostOneInputSchemaProperties(t *testing.T) {
	encoded := json.RawMessage(`{"type":"object","properties":{"alpha":{},"beta":{},"gamma":{}}}`)
	encoded = allowAtMostOneInputSchemaProperties(encoded, "alpha", "beta", "gamma")

	var schema jsonschema.Schema
	require.NoError(t, json.Unmarshal(encoded, &schema))
	resolved, err := schema.Resolve(nil)
	require.NoError(t, err)

	cases := []struct {
		name      string
		input     map[string]any
		wantValid bool
	}{
		{
			name:      "none",
			input:     map[string]any{},
			wantValid: true,
		},
		{
			name:      "alpha",
			input:     map[string]any{"alpha": true},
			wantValid: true,
		},
		{
			name:      "beta",
			input:     map[string]any{"beta": true},
			wantValid: true,
		},
		{
			name:      "gamma",
			input:     map[string]any{"gamma": true},
			wantValid: true,
		},
		{
			name:      "alpha and beta",
			input:     map[string]any{"alpha": true, "beta": true},
			wantValid: false,
		},
		{
			name:      "alpha and gamma",
			input:     map[string]any{"alpha": true, "gamma": true},
			wantValid: false,
		},
		{
			name:      "beta and gamma",
			input:     map[string]any{"beta": true, "gamma": true},
			wantValid: false,
		},
		{
			name:      "all",
			input:     map[string]any{"alpha": true, "beta": true, "gamma": true},
			wantValid: false,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			err := resolved.Validate(&test.input)
			if test.wantValid {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
		})
	}
}

// Checks parameters is untyped and nested schemas omit server-managed fields.
func TestCreateExperimentSchemaShape(t *testing.T) {
	schema := decodeSchema(t, CreateExperimentTool(nil))
	props := schema["properties"].(map[string]any)

	if m, ok := props["parameters"].(map[string]any); ok {
		require.NotContains(t, m, "type")
		require.NotContains(t, m, "items")
	}

	for _, name := range []string{"input_schema", "output_schema"} {
		nested := descend(t, schema, name)
		nestedProps, _ := nested["properties"].(map[string]any)
		for _, field := range []string{"id", "created", "modified"} {
			require.NotContains(t, nestedProps, field, "%s.%s", name, field)
		}
		require.Contains(t, nestedProps, "name")
	}
}

// Checks the schema accepts and rejects the right payloads.
func TestCreateExperimentSchemaValidatesIntendedPayload(t *testing.T) {
	var schema jsonschema.Schema
	require.NoError(t, json.Unmarshal(CreateExperimentTool(nil).InputSchema, &schema))
	resolved, err := schema.Resolve(nil)
	require.NoError(t, err)

	id := ulid.Make().String()
	base := func(extra map[string]any) map[string]any {
		in := map[string]any{
			"task_id": "task", "name": "n", "input_modality": "Text", "output_modality": "Text",
			"renderer": "go", "prompts": []any{},
		}
		for k, v := range extra {
			in[k] = v
		}
		return in
	}
	valid := []map[string]any{
		base(map[string]any{"model_id": id, "parameters": map[string]any{"max_tokens": 4096, "max_tool_turns": 3}}),
		base(map[string]any{"parameters": nil}),
		// Largest and lowercase ULIDs.
		base(map[string]any{"model_id": "7ZZZZZZZZZZZZZZZZZZZZZZZZZ"}),
		base(map[string]any{"model_id": strings.ToLower(id)}),
		base(nil),
		base(map[string]any{"capabilities": []any{map[string]any{"type": "integration_tool", "id": id}}}),
		base(map[string]any{"input_schema": map[string]any{"name": "s", "mime_type": "application/json", "version": "1"}}),
	}
	for i, in := range valid {
		require.NoError(t, resolved.Validate(&in), "payload %d", i)
	}

	invalid := []map[string]any{
		base(map[string]any{"model_id": []any{1, 2, 3}}),
		base(map[string]any{"model_id": "not-a-ulid"}),
		// First character above 7 overflows.
		base(map[string]any{"model_id": "8ZZZZZZZZZZZZZZZZZZZZZZZZZ"}),
		// I is not in the alphabet.
		base(map[string]any{"model_id": "01ARZ3NDEKTSV4RRFFQ69G5FAI"}),
		base(map[string]any{"input_schema": map[string]any{"name": "s", "mime_type": "x", "version": "1", "id": id}}),
	}
	for i, in := range invalid {
		require.Error(t, resolved.Validate(&in), "payload %d", i)
	}
}

// Checks hand-written JSON decodes into the tool inputs.
func TestDecodeInputULIDStringsAndJSONObjects(t *testing.T) {
	id := ulid.Make()

	t.Run("create_experiment", func(t *testing.T) {
		raw := `{"task_id":"t","name":"n","model_id":"` + id.String() + `","input_modality":"Text","output_modality":"Text","renderer":"go","prompts":[],"parameters":{"max_tokens":4096,"max_tool_turns":3},"capabilities":[{"type":"integration_tool","id":"` + id.String() + `"}],"input_schema":{"name":"s","mime_type":"application/json","version":"1"}}`
		in, err := decodeInput[api.ExperimentCreate](json.RawMessage(raw))
		require.NoError(t, err)
		require.Equal(t, id, in.ModelID)
		require.JSONEq(t, `{"max_tokens":4096,"max_tool_turns":3}`, string(in.Parameters))
		require.Equal(t, "s", in.API().InputSchema.Name)
	})

	t.Run("list_experiments", func(t *testing.T) {
		raw := `{"task":"t","query":{"agent_ids":["` + id.String() + `"],"task_ids":["` + id.String() + `"]}}`
		in, err := decodeInput[ListExperimentsInput](json.RawMessage(raw))
		require.NoError(t, err)
		require.Equal(t, []ulid.ULID{id}, in.Query.AgentIDs)
		require.Equal(t, []ulid.ULID{id}, in.Query.TaskIDs)
	})

	t.Run("compare_experiments", func(t *testing.T) {
		other := ulid.Make()
		raw := `{"experiment_id":"` + id.String() + `","compare_experiment_id":"` + other.String() + `"}`
		in, err := decodeInput[api.EvaluationCompareQuery](json.RawMessage(raw))
		require.NoError(t, err)
		require.Equal(t, id, in.ExperimentID)
		require.Equal(t, other, in.CompareExperimentID)
	})

	t.Run("update_experiment_test_cases", func(t *testing.T) {
		raw := `{"experiment_id":"` + id.String() + `","test_case_versions":{"test_case_version_ids":["` + id.String() + `"]}}`
		in, err := decodeInput[UpdateExperimentTestCasesInput](json.RawMessage(raw))
		require.NoError(t, err)
		require.Equal(t, id, in.ExperimentID)
		require.Equal(t, []ulid.ULID{id}, in.TestCaseVersions.TestCaseVersionIDs)
	})

	t.Run("create_agent", func(t *testing.T) {
		raw := `{"name":"a","description":"d","bao":{"objectives":"o","sponsor":{"user_id":"` + id.String() + `","name":"n","email":"e@example.com"}}}`
		in, err := decodeInput[api.AgentCreate](json.RawMessage(raw))
		require.NoError(t, err)
		require.Equal(t, id, in.BAO.Sponsor.UserID)

		agent, err := in.API()
		require.NoError(t, err)
		require.Equal(t, id, agent.BAO.DecodeSponsor().UserID)
	})

	t.Run("update_agent", func(t *testing.T) {
		raw := `{"identifier":"a","agent":{"bao":{"objectives":"o","sponsor":{"user_id":"` + id.String() + `","name":"n","email":"e@example.com"}}}}`
		in, err := decodeInput[UpdateAgentInput](json.RawMessage(raw))
		require.NoError(t, err)
		require.Equal(t, id, in.Agent.BAO.Sponsor.UserID)

		agent, err := in.Agent.Patch(&api.Agent{})
		require.NoError(t, err)
		require.Equal(t, id, agent.BAO.DecodeSponsor().UserID)
	})
}

func decodeErr[T any](raw string) error {
	_, err := decodeInput[T](json.RawMessage(raw))
	return err
}

// Checks decode failures keep their cause and report the field path without echoing values.
func TestDecodeInputErrorFields(t *testing.T) {
	const valid = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	cases := []struct {
		name   string
		raw    string
		field  string
		decode func(string) error
	}{
		{"bad ulid string", `{"experiment_id":"secret-value","test_case_versions":{"test_case_version_ids":[]}}`,
			"experiment_id", decodeErr[UpdateExperimentTestCasesInput]},
		{"bad ulid in array", `{"experiment_id":"` + valid + `","test_case_versions":{"test_case_version_ids":["` + valid + `","secret-value"]}}`,
			"test_case_versions.test_case_version_ids[1]", decodeErr[UpdateExperimentTestCasesInput]},
		{"wrong json type", `{"experiment_id":[1,2],"test_case_versions":null}`,
			"experiment_id", decodeErr[UpdateExperimentTestCasesInput]},
		{"embedded query field", `{"task":"t","query":{"task_ids":["secret-value"]}}`,
			"query.task_ids[0]", decodeErr[ListExperimentsInput]},
		{"nested capability id", `{"capabilities":[{"type":"integration_tool","id":"secret-value"}]}`,
			"capabilities[0].id", decodeErr[api.ExperimentCreate]},
		{"sponsor user_id", `{"name":"a","description":"d","bao":{"objectives":"o","sponsor":{"user_id":"secret-value"}}}`,
			"bao.sponsor.user_id", decodeErr[api.AgentCreate]},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var toolErr *ToolError
			require.ErrorAs(t, tc.decode(tc.raw), &toolErr)
			require.Error(t, toolErr.Unwrap())
			require.Equal(t, tc.field, toolErr.Field())
			require.Contains(t, toolErr.Message(), tc.field)
			require.NotContains(t, toolErr.Message(), "secret-value")
		})
	}
}
