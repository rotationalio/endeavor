package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
)

func TestDecodeInputFailureFields(t *testing.T) {
	tests := []struct {
		name  string
		input string
		field string
	}{
		{"unknown field", `{"status":"ready"}`, "status"},
		{"type mismatch", `{"name":12345}`, "name"},
		{"nested type mismatch", `{"prompts":[{"index":"first"}]}`, "prompts.index"},
		{"invalid ulid has no field path", `{"model_id":"not-a-ulid"}`, ""},
		{"syntax error has no field path", `{"name":`, ""},
		{"not an object", `[]`, ""},
		{"trailing data", `{} {}`, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeInput[api.ExperimentCreate]([]byte(tc.input))
			require.Error(t, err)

			toolErr, ok := err.(*ToolError)
			require.True(t, ok, "expected a *ToolError, got %T", err)
			require.True(t, toolErr.IsDecodeFailure())
			require.Equal(t, tc.field, toolErr.Field())
		})
	}
}

func TestDecodeInputFailureDoesNotExposeValues(t *testing.T) {
	const secret = "SUPERSECRETVALUE"
	inputs := []string{
		`{"unknown_` + secret + `": 1}`,
		`{"name": {"nested": "` + secret + `"}}`,
		`{"model_id": "` + secret + `"}`,
	}

	for _, input := range inputs {
		_, err := decodeInput[api.ExperimentCreate]([]byte(input))
		require.Error(t, err)

		toolErr := err.(*ToolError)
		// Argument values must never appear in what the server logs.
		require.NotContains(t, toolErr.Message(), secret)
		require.NotEmpty(t, toolErr.CauseType())
		if strings.Contains(input, `"name"`) || strings.Contains(input, `"model_id"`) {
			require.NotContains(t, toolErr.Field(), secret)
			require.NotContains(t, toolErr.CauseType(), secret)
		}
	}
}

func TestDecodeFieldPathIsBounded(t *testing.T) {
	input := `{"` + strings.Repeat("a", 1000) + `": 1}`
	_, err := decodeInput[api.ExperimentCreate]([]byte(input))
	require.Error(t, err)
	require.Len(t, err.(*ToolError).Field(), maxFieldPathLength)
}

func TestToolCallAttributesDecodeFailureToDispatchedTool(t *testing.T) {
	inner := CreateExperimentTool(nil)
	call := APITools(Registry{inner})[0]

	_, err := call.Handler(context.Background(), []byte(`{"tool":"create_experiment","input":{"name":12345}}`))
	require.Error(t, err)

	toolErr, ok := err.(*ToolError)
	require.True(t, ok, "expected a *ToolError, got %T", err)
	require.True(t, toolErr.IsDecodeFailure())
	require.Equal(t, "name", toolErr.Field())
	require.NotNil(t, toolErr.Dispatched())
	require.Equal(t, inner.Name, toolErr.Dispatched().Name)
	require.Equal(t, inner.SchemaHash(), toolErr.Dispatched().SchemaHash())

	// A direct call is not attributed to a dispatched tool.
	_, err = inner.Handler(context.Background(), []byte(`{"name":12345}`))
	require.Nil(t, err.(*ToolError).Dispatched())
}

func TestNonDecodeToolErrorsAreNotDecodeFailures(t *testing.T) {
	err := NewToolError("resource not found", nil)
	require.False(t, err.IsDecodeFailure())
	require.Empty(t, err.Field())
	require.Empty(t, err.CauseType())
}
