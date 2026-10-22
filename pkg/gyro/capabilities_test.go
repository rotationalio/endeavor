package gyro

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/ulid"
)

// Verifies descriptive alias rules.
func TestCapabilityNameNormalizesLabels(t *testing.T) {
	for _, test := range []struct {
		server string
		tool   string
		want   capabilities.Name
	}{
		{server: "Github (work)", tool: "Search-Issues!", want: "github_work__search-issues"},
		{server: "GitHub.Work", tool: "Lookup", want: "githubwork__lookup"},
		{server: "Search", tool: "Café", want: "search__caf"},
	} {
		name, err := capabilityName(test.server, test.tool)
		require.NoError(t, err)
		require.Equal(t, test.want, name)
	}

	_, err := capabilityName("!!!", "tool")
	require.Error(t, err)
	_, err = capabilityName("server", "tool")
	require.NoError(t, err)
	_, err = capabilityName("server", strings.Repeat("a", 65))
	require.Error(t, err)
}

// Verifies names resolve to captured tool IDs.
func TestNewMCPBindingsDispatchesSelectedID(t *testing.T) {
	firstID := mcp.ToolID(ulid.Make())
	secondID := mcp.ToolID(ulid.Make())
	set := &testToolSet{
		definitions: []mcp.Tool{
			{ID: firstID, ServerName: "GitHub", Name: "search", Description: "Search issues.", InputSchema: json.RawMessage(`{"type":"object"}`)},
			{ID: secondID, ServerName: "GitHub", Name: "create", InputSchema: json.RawMessage(`{"type":"object"}`)},
		},
		result: mcp.ToolResult{Text: []string{"found"}},
	}

	bindings, err := newMCPBindings(set)
	require.NoError(t, err)
	require.Equal(t, []capabilities.Name{"github__search", "github__create"}, bindings.names)
	definitions, err := (&Runner{capabilities: bindings}).LookupCapabilities(context.Background(), bindings.names)
	require.NoError(t, err)
	require.Len(t, definitions, 2)

	_, callErr := (&Runner{capabilities: bindings}).ExecuteCapability(context.Background(), capabilities.Request{
		CallID:    "call-1",
		Name:      "github__create",
		Arguments: map[string]any{"title": "bug"},
	})
	require.Nil(t, callErr)
	require.Equal(t, []mcp.ToolID{secondID}, set.calls)
	require.JSONEq(t, `{"title":"bug"}`, string(set.arguments[0]))

	callCount := len(set.calls)
	_, callErr = (&Runner{capabilities: bindings}).ExecuteCapability(context.Background(), capabilities.Request{Name: "github__unknown"})
	require.NotNil(t, callErr)
	require.False(t, callErr.Retryable)
	require.Equal(t, callCount, len(set.calls))
}

// Verifies text and structured output.
func TestCapabilityResponseEncodesSupportedResults(t *testing.T) {
	response, err := capabilityResponse(mcp.ToolResult{
		Text:              []string{"one", "two"},
		StructuredContent: json.RawMessage(`{"value":42}`),
	})
	require.NoError(t, err)
	require.Equal(t, capabilities.ResponseKindToolTextContent, response.Kind)
	require.Equal(t, "one\n\ntwo\n\nStructured content (JSON):\n{\"value\":42}", response.Content)

	response, err = capabilityResponse(mcp.ToolResult{StructuredContent: json.RawMessage(`{"value":42}`)})
	require.NoError(t, err)
	require.Equal(t, `{"value":42}`, response.Content)
	_, err = capabilityResponse(mcp.ToolResult{StructuredContent: json.RawMessage(`{`)})
	require.Error(t, err)
}

// Verifies model-safe error classification.
func TestCapabilityErrorKeepsDiagnosticsPrivate(t *testing.T) {
	diagnostic := errors.New("private transport detail")
	toolErr := &mcp.ToolError{Correctable: true, Message: "Check the argument.", Cause: diagnostic}
	mapped := capabilityError(toolErr)
	require.True(t, mapped.Retryable)
	require.Equal(t, "Check the argument.", mapped.Message)
	require.ErrorIs(t, mapped, diagnostic)
	require.NotContains(t, mapped.Error(), "private transport detail")

	terminal := capabilityError(diagnostic)
	require.False(t, terminal.Retryable)
	require.Equal(t, "MCP tool execution failed.", terminal.Message)
}

// testToolSet returns fixed definitions and records routed calls.
type testToolSet struct {
	definitions []mcp.Tool
	result      mcp.ToolResult
	err         error
	calls       []mcp.ToolID
	arguments   []json.RawMessage
}

// Definitions returns the configured definitions.
func (s *testToolSet) Definitions() []mcp.Tool { return s.definitions }

// ExecuteTool records the selected ID and arguments.
func (s *testToolSet) ExecuteTool(_ context.Context, id mcp.ToolID, arguments json.RawMessage) (mcp.ToolResult, error) {
	s.calls = append(s.calls, id)
	s.arguments = append(s.arguments, append(json.RawMessage(nil), arguments...))
	return s.result, s.err
}

// Usage returns no tool usage for these tests.
func (s *testToolSet) Usage() []mcp.ToolUsage { return nil }
