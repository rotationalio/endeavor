package mcp

import (
	"context"
	"encoding/json"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

// Verifies empty and populated requests.
func TestToolServiceLoadsExactSelections(t *testing.T) {
	serverID := ServerID(ulid.Make())
	firstID := ToolID(ulid.Make())
	secondID := ToolID(ulid.Make())
	client := &testToolClient{result: ToolResult{Text: []string{"done"}}}
	store := &testToolStore{records: []ToolRecord{
		{Tool: Tool{ID: firstID, ServerName: "GitHub (work)", Name: "search", InputSchema: json.RawMessage(`{"type":"object"}`)}, ServerID: serverID},
		{Tool: Tool{ID: secondID, ServerName: "GitHub (work)", Name: "create", InputSchema: json.RawMessage(`{"type":"object"}`)}, ServerID: serverID},
	}}
	factory := &testToolFactory{
		clients: map[ServerID]ToolClient{serverID: client},
		calls:   make(map[ServerID]int),
	}
	service, err := NewToolService(store, factory)
	require.NoError(t, err)

	empty, err := service.LoadTools(context.Background(), nil)
	require.NoError(t, err)
	require.Empty(t, empty.Definitions())
	require.Zero(t, store.calls)

	set, err := service.LoadTools(context.Background(), []ToolID{firstID, firstID, secondID})
	require.NoError(t, err)
	require.Equal(t, 1, store.calls)
	require.Equal(t, 1, factory.calls[serverID])
	require.Len(t, set.Definitions(), 2)

	definitions := set.Definitions()
	definitions[0].InputSchema[0] = ' '
	require.JSONEq(t, `{"type":"object"}`, string(set.Definitions()[0].InputSchema))

	result, err := set.ExecuteTool(context.Background(), firstID, json.RawMessage(`{"query":"zed"}`))
	require.NoError(t, err)
	require.Equal(t, []string{"done"}, result.Text)
	require.Equal(t, "search", client.name)
	require.JSONEq(t, `{"query":"zed"}`, string(client.arguments))
	require.Equal(t, uint64(1), set.Usage()[0].Invocations)
	require.Zero(t, set.Usage()[0].Errors)
	require.Len(t, set.Usage()[0].Latencies, 1)

	_, err = set.ExecuteTool(context.Background(), ToolID(ulid.Make()), json.RawMessage(`{}`))
	require.ErrorIs(t, err, ErrToolNotSelected)
	require.Equal(t, 1, client.calls)
}

// Verifies invalid IDs, missing records, and schemas fail.
func TestToolServiceRejectsInvalidSelections(t *testing.T) {
	serverID := ServerID(ulid.Make())
	toolID := ToolID(ulid.Make())
	client := &testToolClient{}
	factory := &testToolFactory{clients: map[ServerID]ToolClient{serverID: client}, calls: make(map[ServerID]int)}

	service, err := NewToolService(&testToolStore{}, factory)
	require.NoError(t, err)
	_, err = service.LoadTools(context.Background(), []ToolID{ulid.Zero})
	require.Error(t, err)

	missing, err := service.LoadTools(context.Background(), []ToolID{toolID})
	require.Nil(t, missing)
	require.ErrorContains(t, err, "was not returned")

	store := &testToolStore{records: []ToolRecord{{
		Tool:     Tool{ID: toolID, Name: "search", ServerName: "server", InputSchema: json.RawMessage(`[]`)},
		ServerID: serverID,
	}}}
	service, err = NewToolService(store, factory)
	require.NoError(t, err)
	_, err = service.LoadTools(context.Background(), []ToolID{toolID})
	require.Error(t, err)
}

// Verifies validations for object schemas and supplies the default if needed.
func TestNormalizeInputSchema(t *testing.T) {
	normalized, err := normalizeInputSchema(nil)
	require.NoError(t, err)
	require.JSONEq(t, `{"type":"object","properties":{}}`, string(normalized))

	normalized, err = normalizeInputSchema(json.RawMessage(`{"type":"object"}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"type":"object"}`, string(normalized))

	_, err = normalizeInputSchema(json.RawMessage(`not-json`))
	require.Error(t, err)
	_, err = normalizeInputSchema(json.RawMessage(`[]`))
	require.Error(t, err)
}

// Checks supported text and structured SDK results.
func TestConvertToolResult(t *testing.T) {
	result, err := convertToolResult(&sdk.CallToolResult{
		Content:           []sdk.Content{&sdk.TextContent{Text: "first"}, &sdk.TextContent{Text: "second"}},
		StructuredContent: map[string]any{"value": 42},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"first", "second"}, result.Text)
	require.JSONEq(t, `{"value":42}`, string(result.StructuredContent))

	result, err = convertToolResult(&sdk.CallToolResult{})
	require.NoError(t, err)
	require.Empty(t, result.Text)
	require.Empty(t, result.StructuredContent)

	_, err = convertToolResult(nil)
	require.Error(t, err)
	_, err = convertToolResult(&sdk.CallToolResult{Content: []sdk.Content{&sdk.ImageContent{}}})
	require.Error(t, err)

	_, err = convertToolResult(&sdk.CallToolResult{IsError: true})
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.True(t, toolErr.Correctable)
	require.NotContains(t, toolErr.Error(), "diagnostic")
	require.ErrorIs(t, err, ErrToolCallFailed)
}

// testToolStore returns a fixed set of selected tool records.
type testToolStore struct {
	records []ToolRecord
	err     error
	calls   int
}

// LoadTools returns the configured tool records.
func (s *testToolStore) LoadTools(context.Context, []ToolID) ([]ToolRecord, error) {
	s.calls++
	return s.records, s.err
}

// testToolFactory returns a client for each server ID.
type testToolFactory struct {
	clients map[ServerID]ToolClient
	calls   map[ServerID]int
	err     error
}

// NewToolClient returns the configured client for a server.
func (f *testToolFactory) NewToolClient(_ context.Context, id ServerID) (ToolClient, error) {
	f.calls[id]++
	if f.err != nil {
		return nil, f.err
	}
	return f.clients[id], nil
}

// testToolClient records calls and returns a fixed result.
type testToolClient struct {
	result    ToolResult
	err       error
	calls     int
	name      string
	arguments json.RawMessage
}

// ExecuteTool records the remote name and arguments.
func (c *testToolClient) ExecuteTool(_ context.Context, name string, arguments json.RawMessage) (ToolResult, error) {
	c.calls++
	c.name = name
	c.arguments = append(json.RawMessage(nil), arguments...)
	return c.result, c.err
}
