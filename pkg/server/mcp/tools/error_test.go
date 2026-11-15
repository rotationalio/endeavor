package tools_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

// Checks decoder failures expose safe field details without returning raw decoder errors.
func TestToolInputErrorsReportSafeCategories(t *testing.T) {
	tests := []struct {
		name         string
		tool         tools.Tool
		input        string
		wantMessage  string
		wantField    string
		wantCategory string
	}{
		{
			name:         "wrong type",
			tool:         tools.CreateAgentTool(nil),
			input:        `{"name":12,"description":"description"}`,
			wantMessage:  "invalid tool arguments: field name must be a string",
			wantField:    "name",
			wantCategory: tools.CategoryWrongType,
		},
		{
			name:         "unknown field",
			tool:         tools.CreateAgentTool(nil),
			input:        `{"name":"name","description":"description","extra":true}`,
			wantMessage:  `invalid tool arguments: unknown field "extra"`,
			wantField:    "extra",
			wantCategory: tools.CategoryUnknownField,
		},
		{
			name:         "nested field",
			tool:         tools.ListExperimentsTool(nil),
			input:        `{"task":"task","query":{"task_ids":[42]}}`,
			wantMessage:  "invalid tool arguments: field query.task_ids[0] must be a string",
			wantField:    "query.task_ids[0]",
			wantCategory: tools.CategoryWrongType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.tool.Handler(context.Background(), json.RawMessage(tt.input))
			require.Error(t, err)

			toolErr, ok := errors.AsType[*tools.ToolError](err)
			require.True(t, ok)
			require.Equal(t, tools.OutcomeInvalidArgs, toolErr.Outcome())
			require.Equal(t, tt.wantCategory, toolErr.Category())
			require.Equal(t, tt.wantField, toolErr.Field())
			require.Equal(t, tt.wantMessage, toolErr.Message())
		})
	}
}

// Checks an unavailable tool is classified as a not-found outcome.
func TestUnknownToolErrorHasNotFoundOutcome(t *testing.T) {
	call := tools.APITools(nil, nil)[0]
	_, err := call.Handler(context.Background(), json.RawMessage(`{"tool":"missing_tool"}`))
	require.Error(t, err)

	toolErr, ok := errors.AsType[*tools.ToolError](err)
	require.True(t, ok)
	require.Equal(t, tools.OutcomeNotFound, toolErr.Outcome())
}

// Checks invalid result JSON is reported once as a wrapper-owned internal failure.
func TestToolCallReportsInvalidResult(t *testing.T) {
	// Use an uninstrumented handler to exercise the wrapper's defensive JSON check.
	registry := tools.Registry{{
		Name: tools.StatusToolName,
		Handler: func(context.Context, json.RawMessage) (json.RawMessage, error) {
			return json.RawMessage(`{"invalid":`), nil
		},
	}}
	var reported error
	calls := 0
	call := tools.APITools(registry, func(_ context.Context, tool tools.Tool, err error) {
		require.Equal(t, tools.ToolCallToolName, tool.Name)
		reported = err
		calls++
	})[0]

	_, err := call.Handler(context.Background(), json.RawMessage(`{"tool":"status"}`))

	require.Error(t, err)
	require.Same(t, err, reported)
	require.Equal(t, 1, calls)
	toolErr, ok := errors.AsType[*tools.ToolError](err)
	require.True(t, ok)
	require.Equal(t, tools.OutcomeInternal, toolErr.Outcome())
	require.Equal(t, "selected tool returned invalid JSON", toolErr.Message())
}
