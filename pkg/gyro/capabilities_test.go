package gyro_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// Verifies descriptive alias rules.
func TestCapabilityNameNormalizesLabels(t *testing.T) {
	tests := []struct {
		name   string
		server string
		tool   string
		want   capabilities.Name
	}{
		{name: "punctuation and whitespace", server: "Github (work)", tool: "Search-Issues!", want: "github_work__search-issues"},
		{name: "unsupported punctuation is removed", server: "GitHub.Work", tool: "Lookup", want: "githubwork__lookup"},
		{name: "non-ASCII characters are removed", server: "Search", tool: "Café", want: "search__caf"},
		{name: "whitespace is collapsed", server: "  GitHub\tWork\nTeam ", tool: "Search Issues", want: "github_work_team__search_issues"},
		{name: "underscores and hyphens are preserved", server: "my_server-name", tool: "list-items_v2", want: "my_server-name__list-items_v2"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Normalize the integration and remote tool labels.
			name, err := gyro.CapabilityNameForTest(test.server, test.tool)

			// The resulting name matches the expected Horizon alias.
			require.NoError(t, err)
			require.Equal(t, test.want, name)
		})
	}
}

// Rejects labels that cannot form a valid Horizon capability name.
func TestCapabilityNameRejectsInvalidLabels(t *testing.T) {
	tests := []struct {
		name    string
		server  string
		tool    string
		wantErr error
	}{
		{name: "empty normalized server", server: "!!!", tool: "tool", wantErr: gyro.ErrCapabilityLabelEmpty},
		{name: "empty normalized tool", server: "server", tool: "!!!", wantErr: gyro.ErrCapabilityLabelEmpty},
		{name: "name exceeds Horizon limit", server: "server", tool: strings.Repeat("a", 65)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := gyro.CapabilityNameForTest(test.server, test.tool)
			if test.wantErr != nil {
				require.ErrorIs(t, err, test.wantErr)
				return
			}
			require.Error(t, err)
		})
	}

	// A 64-character combined alias is accepted at the current limit.
	name, err := gyro.CapabilityNameForTest("s", strings.Repeat("a", 61))
	require.NoError(t, err)
	require.Len(t, name, 64)
}

// Verifies names resolve to captured tool IDs.
func TestNewMCPBindingsDispatchesSelectedID(t *testing.T) {
	firstID := mcp.ToolID(ulid.Make())
	secondID := mcp.ToolID(ulid.Make())
	serverID := mcp.ServerID(ulid.Make())
	set := &testToolSet{
		definitions: []mcp.Tool{
			{ID: firstID, ServerName: "GitHub", Name: "search", Description: "Search issues.", InputSchema: json.RawMessage(`{"type":"object"}`)},
			{ID: secondID, ServerName: "GitHub", Name: "create", InputSchema: json.RawMessage(`{"type":"object"}`)},
		},
		serverIDs: map[mcp.ToolID]mcp.ServerID{firstID: serverID, secondID: serverID},
		result:    mcp.ToolResult{Text: []string{"found"}},
	}

	runner, names, err := gyro.NewRunnerWithMCPToolsForTest(set)
	require.NoError(t, err)
	require.Equal(t, []capabilities.Name{"github__search", "github__create"}, names)
	definitions, err := runner.LookupCapabilities(context.Background(), names)
	require.NoError(t, err)
	require.Len(t, definitions, 2)

	_, callErr := runner.ExecuteCapability(context.Background(), capabilities.Request{
		CallID:    "call-1",
		Name:      "github__create",
		Arguments: map[string]any{"title": "bug"},
	})
	require.Nil(t, callErr)
	require.Equal(t, []mcp.ToolID{secondID}, set.calls)
	require.JSONEq(t, `{"title":"bug"}`, string(set.arguments[0]))

	callCount := len(set.calls)
	_, callErr = runner.ExecuteCapability(context.Background(), capabilities.Request{Name: "github__unknown"})
	require.NotNil(t, callErr)
	require.False(t, callErr.Retryable)
	require.Equal(t, callCount, len(set.calls))
}

// Dispatches identical remote tool names through their separate server namespaces.
func TestMCPBindingsDispatchSameToolNameToSeparateServers(t *testing.T) {
	firstID := mcp.ToolID(ulid.Make())
	secondID := mcp.ToolID(ulid.Make())
	set := &testToolSet{
		definitions: []mcp.Tool{
			{ID: firstID, ServerName: "GitHub Work", Name: "search", InputSchema: json.RawMessage(`{"type":"object"}`)},
			{ID: secondID, ServerName: "GitLab Work", Name: "search", InputSchema: json.RawMessage(`{"type":"object"}`)},
		},
		serverIDs: map[mcp.ToolID]mcp.ServerID{
			firstID:  mcp.ServerID(ulid.Make()),
			secondID: mcp.ServerID(ulid.Make()),
		},
	}

	runner, names, err := gyro.NewRunnerWithMCPToolsForTest(set)
	require.NoError(t, err)
	require.Equal(t, []capabilities.Name{"github_work__search", "gitlab_work__search"}, names)

	_, callErr := runner.ExecuteCapability(context.Background(), capabilities.Request{Name: "gitlab_work__search"})
	require.Nil(t, callErr)
	require.Equal(t, []mcp.ToolID{secondID}, set.calls)
}

// Verifies text and structured output.
func TestCapabilityResponseEncodesSupportedResults(t *testing.T) {
	t.Run("mixed content", func(t *testing.T) {
		response, err := gyro.CapabilityResponseForTest(mcp.ToolResult{
			Text:              []string{"one", "two"},
			StructuredContent: json.RawMessage(`{"value":42}`),
		})
		require.NoError(t, err)
		require.Equal(t, capabilities.ResponseKindToolTextContent, response.Kind)
		require.Equal(t, "one\n\ntwo\n\nStructured content (JSON):\n{\"value\":42}", response.Content)
	})

	t.Run("structured content only", func(t *testing.T) {
		response, err := gyro.CapabilityResponseForTest(mcp.ToolResult{StructuredContent: json.RawMessage(`{"value":42}`)})
		require.NoError(t, err)
		require.Equal(t, `{"value":42}`, response.Content)
	})

	t.Run("malformed structured content", func(t *testing.T) {
		_, err := gyro.CapabilityResponseForTest(mcp.ToolResult{StructuredContent: json.RawMessage(`{`)})
		require.Error(t, err)
	})
}

// Verifies model-safe error classification.
func TestCapabilityErrorKeepsDiagnosticsPrivate(t *testing.T) {
	diagnostic := errors.New("private transport detail")
	toolErr := &mcp.ToolError{Correctable: true, Message: "Check the argument.", Cause: diagnostic}
	mapped := gyro.CapabilityErrorForTest(toolErr)
	require.True(t, mapped.Retryable)
	require.Equal(t, "Check the argument.", mapped.Message)
	require.ErrorIs(t, mapped, diagnostic)
	require.NotContains(t, mapped.Error(), "private transport detail")

	terminal := gyro.CapabilityErrorForTest(diagnostic)
	require.False(t, terminal.Retryable)
	require.Equal(t, "MCP tool execution failed.", terminal.Message)
}

// Rejects normalized namespace collisions across distinct servers.
func TestNewMCPBindingsRejectsDuplicateServerNamespaces(t *testing.T) {
	firstID := mcp.ToolID(ulid.Make())
	secondID := mcp.ToolID(ulid.Make())
	set := &testToolSet{
		definitions: []mcp.Tool{
			{ID: firstID, ServerName: "Git.Hub", Name: "search", InputSchema: json.RawMessage(`{"type":"object"}`)},
			{ID: secondID, ServerName: "GitHub", Name: "create", InputSchema: json.RawMessage(`{"type":"object"}`)},
		},
		serverIDs: map[mcp.ToolID]mcp.ServerID{
			firstID:  mcp.ServerID(ulid.Make()),
			secondID: mcp.ServerID(ulid.Make()),
		},
	}

	_, _, err := gyro.NewRunnerWithMCPToolsForTest(set)
	require.ErrorContains(t, err, "same namespace")
}

// Covers tool binding behavior for empty and selected MCP tool sets.
func TestRunnerBindTools(t *testing.T) {
	selectedID := mcp.ToolID(ulid.Make())
	serverID := mcp.ServerID(ulid.Make())
	validSet := &testToolSet{
		definitions: []mcp.Tool{{
			ID:          selectedID,
			ServerName:  "GitHub",
			Name:        "search",
			InputSchema: json.RawMessage(`{"type":"object"}`),
		}},
		serverIDs: map[mcp.ToolID]mcp.ServerID{selectedID: serverID},
	}

	t.Run("empty selection clears capabilities", func(t *testing.T) {
		runner := gyro.NewRunnerWithDependenciesForTest(gyro.MCPDependencies{
			Tools: &testToolLoader{set: validSet},
			Usage: testToolUsageRecorder{},
		})
		tsk := &task.Task{}
		require.NoError(t, gyro.BindToolsForTest(runner, context.Background(), tsk, []mcp.ToolID{selectedID}))

		err := gyro.BindToolsForTest(runner, context.Background(), tsk, nil)

		require.NoError(t, err)
		require.Nil(t, tsk.Capabilities)
		_, err = runner.LookupCapabilities(context.Background(), []capabilities.Name{"github__search"})
		require.ErrorIs(t, err, capabilities.ErrNotFound)
	})

	t.Run("selected tools require execution dependencies", func(t *testing.T) {
		runner := gyro.NewRunnerWithDependenciesForTest(gyro.MCPDependencies{})
		err := gyro.BindToolsForTest(runner, context.Background(), &task.Task{}, []mcp.ToolID{selectedID})

		require.ErrorIs(t, err, gyro.ErrMCPToolExecutionDependenciesRequired)
	})

	t.Run("loader errors are returned", func(t *testing.T) {
		loader := &testToolLoader{err: errors.ErrNotFound}
		runner := gyro.NewRunnerWithDependenciesForTest(gyro.MCPDependencies{
			Tools: loader,
			Usage: testToolUsageRecorder{},
		})

		err := gyro.BindToolsForTest(runner, context.Background(), &task.Task{}, []mcp.ToolID{selectedID})

		require.ErrorIs(t, err, errors.ErrNotFound)
		require.Equal(t, []mcp.ToolID{selectedID}, loader.ids)
	})

	t.Run("invalid tool definitions are rejected", func(t *testing.T) {
		invalidSet := &testToolSet{
			definitions: []mcp.Tool{{ID: selectedID, ServerName: "GitHub", Name: "search", InputSchema: json.RawMessage(`{"type":"object"}`)}},
		}
		loader := &testToolLoader{set: invalidSet}
		runner := gyro.NewRunnerWithDependenciesForTest(gyro.MCPDependencies{
			Tools: loader,
			Usage: testToolUsageRecorder{},
		})

		err := gyro.BindToolsForTest(runner, context.Background(), &task.Task{}, []mcp.ToolID{selectedID})

		require.ErrorContains(t, err, "no selected server")
	})

	t.Run("selected tools are bound to the task", func(t *testing.T) {
		loader := &testToolLoader{set: validSet}
		runner := gyro.NewRunnerWithDependenciesForTest(gyro.MCPDependencies{
			Tools: loader,
			Usage: testToolUsageRecorder{},
		})
		tsk := &task.Task{}

		err := gyro.BindToolsForTest(runner, context.Background(), tsk, []mcp.ToolID{selectedID})

		require.NoError(t, err)
		require.Equal(t, []mcp.ToolID{selectedID}, loader.ids)
		require.Equal(t, []capabilities.Name{"github__search"}, tsk.Capabilities)
		definitions, err := runner.LookupCapabilities(context.Background(), tsk.Capabilities)
		require.NoError(t, err)
		require.Len(t, definitions, 1)
		require.Equal(t, capabilities.Name("github__search"), definitions[0].Name)
	})
}

// testToolSet returns fixed definitions and records routed calls.
type testToolSet struct {
	definitions []mcp.Tool
	serverIDs   map[mcp.ToolID]mcp.ServerID
	result      mcp.ToolResult
	err         error
	calls       []mcp.ToolID
	arguments   []json.RawMessage
}

// Definitions returns the configured definitions.
func (s *testToolSet) Definitions() []mcp.Tool { return s.definitions }

// ServerID returns the configured server for a selected tool.
func (s *testToolSet) ServerID(id mcp.ToolID) (mcp.ServerID, bool) {
	serverID, ok := s.serverIDs[id]
	return serverID, ok
}

// ExecuteTool records the selected ID and arguments.
func (s *testToolSet) ExecuteTool(_ context.Context, id mcp.ToolID, arguments json.RawMessage) (mcp.ToolResult, error) {
	s.calls = append(s.calls, id)
	s.arguments = append(s.arguments, append(json.RawMessage(nil), arguments...))
	return s.result, s.err
}

// Usage returns no tool usage for these tests.
func (s *testToolSet) Usage() []mcp.ToolUsage { return nil }

type testToolLoader struct {
	set mcp.ToolSet
	err error
	ids []mcp.ToolID
}

func (l *testToolLoader) LoadTools(_ context.Context, ids []mcp.ToolID) (mcp.ToolSet, error) {
	l.ids = append([]mcp.ToolID(nil), ids...)
	return l.set, l.err
}

type testToolUsageRecorder struct{}

func (testToolUsageRecorder) RecordToolUsage(context.Context, []mcp.ToolUsage) error { return nil }
