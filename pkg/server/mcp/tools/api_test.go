package tools

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Checks that generic calls delegate to the selected named tool with its JSON arguments.
func TestToolCallDelegatesToNamedTool(t *testing.T) {
	// Arrange a named tool that records the supplied arguments.
	var received map[string]string
	registry := Registry{{
		Name:        StatusToolName,
		Description: "Fixture tool.",
		InputSchema: json.RawMessage(`{"type":"object"}`),
		Behavior:    Behavior{ReadOnly: true},
		Handler: func(_ context.Context, raw json.RawMessage) (json.RawMessage, error) {
			received = make(map[string]string)
			err := json.Unmarshal(raw, &received)
			return json.RawMessage(`{"ok":true}`), err
		},
	}}

	// Invoke the generic dispatcher and inspect both the delegated input and result.
	call := APITools(registry, nil)[0]
	result, err := call.Handler(context.Background(), json.RawMessage(`{"tool":"status","input":{"key":"value"}}`))
	require.NoError(t, err)
	require.Equal(t, map[string]string{"key": "value"}, received)
	var output ToolCallOutput
	require.NoError(t, json.Unmarshal(result, &output))
	require.Equal(t, "status", output.Tool)
	require.JSONEq(t, `{"ok":true}`, string(output.Result))
}

// Checks that help exposes a concise index and the selected tool's full input schema.
func TestToolHelpListsToolsAndReturnsDetails(t *testing.T) {
	// Arrange one tool with a recognizable schema.
	registry := Registry{{
		Name:        StatusToolName,
		Description: "Fixture tool.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"sample":{"type":"string"}}}`),
		Behavior:    Behavior{ReadOnly: true},
		Handler:     func(context.Context, json.RawMessage) (json.RawMessage, error) { return json.RawMessage(`{}`), nil },
	}}
	help := APITools(registry, nil)[1]

	// Request the index, then the detailed schema.
	index, err := help.Handler(context.Background(), json.RawMessage(`{}`))
	require.NoError(t, err)
	var listed ToolHelpOutput
	require.NoError(t, json.Unmarshal(index, &listed))
	require.Len(t, listed.Tools, 1)
	require.Equal(t, "status", listed.Tools[0].Name)
	require.Empty(t, listed.Tools[0].InputSchema)

	details, err := help.Handler(context.Background(), json.RawMessage(`{"tool":"status"}`))
	require.NoError(t, err)
	var described ToolHelpOutput
	require.NoError(t, json.Unmarshal(details, &described))
	require.NotNil(t, described.Tool)
	require.JSONEq(t, string(registry[0].InputSchema), string(described.Tool.InputSchema))
}

// Checks that generic tools cannot invoke tools outside their allowed registry.
func TestToolCallRejectsUnavailableTool(t *testing.T) {
	// Build the generic tools with an empty allowlisted registry.
	call := APITools(nil, nil)[0]

	// A name not present in the registry must not be dispatched.
	_, err := call.Handler(context.Background(), json.RawMessage(`{"tool":"create_agent","input":{}}`))
	require.ErrorContains(t, err, `tool name "create_agent" is unknown or unavailable`)
}
