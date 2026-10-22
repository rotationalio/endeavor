package mcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/ulid"
)

// Verifies empty, duplicate, and populated selections.
func TestToolServiceLoadsExactSelections(t *testing.T) {
	t.Run("empty selections avoid storage and client creation", func(t *testing.T) {
		factory := &testToolFactory{
			clients: make(map[mcp.ServerID]mcp.ToolClient),
			calls:   make(map[mcp.ServerID]int),
		}
		service := newTestToolService(t, &testToolStore{}, factory)

		set, err := service.LoadTools(context.Background(), nil)
		require.NoError(t, err)
		require.Empty(t, set.Definitions())
		require.Zero(t, factory.totalCalls())
	})

	t.Run("duplicate IDs produce one definition", func(t *testing.T) {
		serverID := mcp.ServerID(ulid.Make())
		firstID := mcp.ToolID(ulid.Make())
		secondID := mcp.ToolID(ulid.Make())
		client := &testToolClient{result: mcp.ToolResult{Text: []string{"done"}}}
		store := &testToolStore{records: []mcp.ToolRecord{
			{Tool: mcp.Tool{ID: firstID, ServerName: "GitHub (work)", Name: "search", InputSchema: json.RawMessage(`{"type":"object"}`)}, ServerID: serverID},
			{Tool: mcp.Tool{ID: secondID, ServerName: "GitHub (work)", Name: "create", InputSchema: json.RawMessage(`{"type":"object"}`)}, ServerID: serverID},
		}}

		factory := newTestToolFactory(serverID, client)
		service := newTestToolService(t, store, factory)

		set, err := service.LoadTools(context.Background(), []mcp.ToolID{firstID, firstID, secondID})
		require.NoError(t, err)

		// Both requested definitions share one server client.
		require.Equal(t, 1, store.calls)
		require.Equal(t, 1, factory.calls[serverID])
		require.Len(t, set.Definitions(), 2)

		// The server identity is available without exposing a mutable route.
		selectedServerID, ok := set.ServerID(firstID)
		require.True(t, ok)
		require.Equal(t, serverID, selectedServerID)
		_, ok = set.ServerID(mcp.ToolID(ulid.Make()))
		require.False(t, ok)

		// Definition snapshots do not share schema bytes with the set.
		definitions := set.Definitions()
		definitions[0].InputSchema[0] = ' '
		require.JSONEq(t, `{"type":"object"}`, string(set.Definitions()[0].InputSchema))
	})

	t.Run("only bound IDs dispatch", func(t *testing.T) {
		serverID := mcp.ServerID(ulid.Make())
		toolID := mcp.ToolID(ulid.Make())
		client := &testToolClient{result: mcp.ToolResult{Text: []string{"done"}}}
		factory := newTestToolFactory(serverID, client)
		service := newTestToolService(t, &testToolStore{records: []mcp.ToolRecord{{
			Tool: mcp.Tool{ID: toolID, ServerName: "GitHub", Name: "search"}, ServerID: serverID,
		}}}, factory)
		set, err := service.LoadTools(context.Background(), []mcp.ToolID{toolID})
		require.NoError(t, err)

		// A selected call uses the original remote name and request arguments.
		result, err := set.ExecuteTool(context.Background(), toolID, json.RawMessage(`{"query":"zed"}`))
		require.NoError(t, err)
		require.Equal(t, []string{"done"}, result.Text)
		require.Equal(t, "search", client.name)
		require.JSONEq(t, `{"query":"zed"}`, string(client.arguments))

		// An unselected ID fails before reaching the remote client.
		_, err = set.ExecuteTool(context.Background(), mcp.ToolID(ulid.Make()), json.RawMessage(`{}`))
		require.ErrorIs(t, err, mcp.ErrToolNotSelected)
		require.Equal(t, 1, client.calls)
		require.Equal(t, uint64(1), set.Usage()[0].Invocations)
		require.Zero(t, set.Usage()[0].Errors)
		require.Len(t, set.Usage()[0].Latencies, 1)
	})
}

// Records invocation and failure deltas by server.
func TestToolSetTracksUsageByServer(t *testing.T) {
	firstServerID := mcp.ServerID(ulid.Make())
	secondServerID := mcp.ServerID(ulid.Make())
	firstToolID := mcp.ToolID(ulid.Make())
	secondToolID := mcp.ToolID(ulid.Make())
	firstClient := &testToolClient{result: mcp.ToolResult{Text: []string{"ok"}}}
	secondClient := &testToolClient{err: errors.New("remote failure")}
	store := &testToolStore{records: []mcp.ToolRecord{
		{Tool: mcp.Tool{ID: firstToolID, ServerName: "first", Name: "one"}, ServerID: firstServerID},
		{Tool: mcp.Tool{ID: secondToolID, ServerName: "second", Name: "two"}, ServerID: secondServerID},
	}}
	factory := newTestToolFactory(firstServerID, firstClient)
	factory.clients[secondServerID] = secondClient
	service := newTestToolService(t, store, factory)

	set, err := service.LoadTools(context.Background(), []mcp.ToolID{firstToolID, secondToolID})
	require.NoError(t, err)

	// Repeated successful calls and a failed call are recorded per server.
	for i := 0; i < 2; i++ {
		_, err = set.ExecuteTool(context.Background(), firstToolID, json.RawMessage(`{}`))
		require.NoError(t, err)
	}
	_, err = set.ExecuteTool(context.Background(), secondToolID, json.RawMessage(`{}`))
	require.Error(t, err)

	usage := set.Usage()
	require.Len(t, usage, 2)
	require.Equal(t, firstServerID, usage[0].ServerID)
	require.Equal(t, uint64(2), usage[0].Invocations)
	require.Zero(t, usage[0].Errors)
	require.Equal(t, secondServerID, usage[1].ServerID)
	require.Equal(t, uint64(1), usage[1].Invocations)
	require.Equal(t, uint64(1), usage[1].Errors)
	require.Len(t, usage[0].Latencies, 2)
	require.Len(t, usage[1].Latencies, 1)

	// Usage snapshots do not expose the set's latency slices.
	usage[0].Latencies[0] = 0
	require.NotZero(t, set.Usage()[0].Latencies[0])
}

// Verifies invalid IDs, missing records, and malformed schemas fail.
func TestToolServiceRejectsInvalidSelections(t *testing.T) {
	serverID := mcp.ServerID(ulid.Make())
	toolID := mcp.ToolID(ulid.Make())
	factory := newTestToolFactory(serverID, &testToolClient{})

	t.Run("zero ID", func(t *testing.T) {
		service := newTestToolService(t, &testToolStore{}, factory)
		_, err := service.LoadTools(context.Background(), []mcp.ToolID{ulid.Zero})
		require.Error(t, err)
	})

	t.Run("store reports a missing record", func(t *testing.T) {
		service := newTestToolService(t, &testToolStore{err: errors.ErrNotFound}, factory)
		set, err := service.LoadTools(context.Background(), []mcp.ToolID{toolID})
		require.Nil(t, set)
		require.ErrorIs(t, err, errors.ErrNotFound)
	})

	t.Run("malformed schema", func(t *testing.T) {
		store := &testToolStore{records: []mcp.ToolRecord{{
			Tool:     mcp.Tool{ID: toolID, Name: "search", ServerName: "server", InputSchema: json.RawMessage(`[]`)},
			ServerID: serverID,
		}}}
		service := newTestToolService(t, store, factory)
		_, err := service.LoadTools(context.Background(), []mcp.ToolID{toolID})
		require.Error(t, err)
	})

	t.Run("client factory returns no client", func(t *testing.T) {
		store := &testToolStore{records: []mcp.ToolRecord{{
			Tool:     mcp.Tool{ID: toolID, Name: "search", ServerName: "server"},
			ServerID: serverID,
		}}}
		service := newTestToolService(t, store, newTestToolFactory(serverID, nil))

		_, err := service.LoadTools(context.Background(), []mcp.ToolID{toolID})
		require.ErrorContains(t, err, "returned no client")
	})
}

// Verifies schema defaults and rejects invalid schema data.
func TestNormalizeInputSchema(t *testing.T) {
	tests := []struct {
		name    string
		schema  json.RawMessage
		want    string
		wantErr bool
	}{
		{name: "missing schema", want: `{"type":"object","properties":{}}`},
		{name: "object schema", schema: json.RawMessage(`{"type":"object"}`), want: `{"type":"object"}`},
		{name: "invalid JSON", schema: json.RawMessage(`not-json`), wantErr: true},
		{name: "non-object schema", schema: json.RawMessage(`[]`), wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Normalize the stored schema or report its decoding error.
			got, err := mcp.NormalizeInputSchemaForTest(test.schema)
			if test.wantErr {
				require.Error(t, err)
				return
			}

			// The returned schema preserves valid content or uses the default.
			require.NoError(t, err)
			require.JSONEq(t, test.want, string(got))
		})
	}
}

// Checks supported, empty, and failing SDK results.
func TestConvertToolResult(t *testing.T) {
	t.Run("text and structured content", func(t *testing.T) {
		result, err := mcp.ConvertToolResultForTest(&sdk.CallToolResult{
			Content:           []sdk.Content{&sdk.TextContent{Text: "first"}, &sdk.TextContent{Text: "second"}},
			StructuredContent: map[string]any{"value": 42},
		})
		require.NoError(t, err)
		require.Equal(t, []string{"first", "second"}, result.Text)
		require.JSONEq(t, `{"value":42}`, string(result.StructuredContent))
	})

	t.Run("empty result", func(t *testing.T) {
		result, err := mcp.ConvertToolResultForTest(&sdk.CallToolResult{})
		require.NoError(t, err)
		require.Empty(t, result.Text)
		require.Empty(t, result.StructuredContent)
	})

	t.Run("unsupported content", func(t *testing.T) {
		_, err := mcp.ConvertToolResultForTest(&sdk.CallToolResult{Content: []sdk.Content{&sdk.ImageContent{}}})
		require.Error(t, err)
	})

	t.Run("missing result", func(t *testing.T) {
		_, err := mcp.ConvertToolResultForTest(nil)
		require.Error(t, err)
	})

	t.Run("tool error is safe and correctable", func(t *testing.T) {
		_, err := mcp.ConvertToolResultForTest(&sdk.CallToolResult{IsError: true})
		var toolErr *mcp.ToolError
		require.ErrorAs(t, err, &toolErr)
		require.True(t, toolErr.Correctable)
		require.NotContains(t, toolErr.Error(), "diagnostic")
		require.ErrorIs(t, err, mcp.ErrToolCallFailed)
	})
}

// Runs the SDK client adapter against a local MCP tool endpoint.
func TestToolClientExecutesRemoteTool(t *testing.T) {
	var received json.RawMessage
	server := sdk.NewServer(&sdk.Implementation{
		Name:    "tool-client-test",
		Title:   "Tool client test",
		Version: "1.0.0",
	}, nil)
	server.AddTool(&sdk.Tool{Name: "calculate", InputSchema: map[string]any{"type": "object"}},
		func(_ context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			received = append(json.RawMessage(nil), request.Params.Arguments...)
			return &sdk.CallToolResult{
				Content:           []sdk.Content{&sdk.TextContent{Text: "42"}},
				StructuredContent: map[string]any{"value": 42},
			}, nil
		})
	handler := sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server },
		&sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)

	client, err := mcp.NewClient(context.Background(), mcp.ConnectionConfig{
		IntegrationID: ulid.Make(),
		Endpoint:      httpServer.URL,
	}, nil)
	require.NoError(t, err)

	result, err := mcp.NewToolClient(client).ExecuteTool(context.Background(), "calculate", json.RawMessage(`{"value":21}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"value":21}`, string(received))
	require.Equal(t, []string{"42"}, result.Text)
	require.JSONEq(t, `{"value":42}`, string(result.StructuredContent))
}

// testToolStore returns a fixed set of selected tool records.
type testToolStore struct {
	records []mcp.ToolRecord
	err     error
	calls   int
}

// LoadTools returns the configured tool records.
func (s *testToolStore) LoadTools(context.Context, []mcp.ToolID) ([]mcp.ToolRecord, error) {
	s.calls++
	return s.records, s.err
}

// testToolFactory returns a client for each server ID.
type testToolFactory struct {
	clients map[mcp.ServerID]mcp.ToolClient
	calls   map[mcp.ServerID]int
	err     error
}

// testToolClient records calls and returns a fixed result.
type testToolClient struct {
	result    mcp.ToolResult
	err       error
	calls     int
	name      string
	arguments json.RawMessage
}

// newTestToolService constructs a tool service with the test dependencies.
func newTestToolService(t *testing.T, store mcp.ToolStore, factory mcp.ToolClientFactory) *mcp.ToolService {
	t.Helper()
	service, err := mcp.NewToolService(store, factory)
	require.NoError(t, err)
	return service
}

// newTestToolFactory creates a factory with one configured server client.
func newTestToolFactory(serverID mcp.ServerID, client mcp.ToolClient) *testToolFactory {
	return &testToolFactory{
		clients: map[mcp.ServerID]mcp.ToolClient{serverID: client},
		calls:   make(map[mcp.ServerID]int),
	}
}

// totalCalls returns the number of client factory calls.
func (f *testToolFactory) totalCalls() int {
	var total int
	for _, calls := range f.calls {
		total += calls
	}
	return total
}

// NewToolClient returns the configured client for a server.
func (f *testToolFactory) NewToolClient(_ context.Context, id mcp.ServerID) (mcp.ToolClient, error) {
	f.calls[id]++
	if f.err != nil {
		return nil, f.err
	}
	return f.clients[id], nil
}

// ExecuteTool records the remote name and arguments.
func (c *testToolClient) ExecuteTool(_ context.Context, name string, arguments json.RawMessage) (mcp.ToolResult, error) {
	c.calls++
	c.name = name
	c.arguments = append(json.RawMessage(nil), arguments...)
	return c.result, c.err
}
