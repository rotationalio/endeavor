package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/x/rlog"
)

// captureLogs replaces the default logger with one writing JSON to a buffer.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	prev := rlog.Default()
	rlog.SetDefault(rlog.New(slog.New(slog.NewJSONHandler(buf, rlog.MergeWithCustomLevels(nil)))))
	t.Cleanup(func() { rlog.SetDefault(prev) })
	return buf
}

// decodingTool is a create_experiment stand-in that strictly decodes its arguments.
func decodingTool() tools.Tool {
	type input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	return tools.Tool{
		Name:        tools.CreateExperimentToolName,
		Description: "Test tool.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"},"description":{"type":"string"}},"additionalProperties":false}`),
		Handler: func(_ context.Context, raw json.RawMessage) (json.RawMessage, error) {
			var in input
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&in); err != nil && err != io.EOF {
				return nil, tools.NewDecodeError("invalid tool arguments", err)
			}
			return json.RawMessage(`{}`), nil
		},
	}
}

// logRecords parses the captured JSON log lines.
func logRecords(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var records []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var record map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &record))
		records = append(records, record)
	}
	return records
}

// callThroughSDK serves the registry over an in-memory transport and calls a tool.
func callThroughSDK(t *testing.T, registry tools.Registry, name string, args map[string]any) *sdk.CallToolResult {
	t.Helper()
	cfg, err := newServerConfig(config.MCPServerConfig{Enabled: true, AllowWrites: true, AllowDestructive: true})
	require.NoError(t, err)
	server, err := newServer(Metadata{Name: "test", Version: "0.0.1"}, registry, cfg)
	require.NoError(t, err)

	ctx := context.Background()
	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	serverSession, err := server.sdk.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })

	client := sdk.NewClient(&sdk.Implementation{Name: "client", Version: "0.0.1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	result, err := session.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	return result
}

// warnings returns the decode-failure warnings in the captured logs.
func warnings(t *testing.T, buf *bytes.Buffer) []map[string]any {
	var out []map[string]any
	for _, record := range logRecords(t, buf) {
		if record["msg"] == "MCP tool arguments failed decoding" {
			out = append(out, record)
		}
	}
	return out
}

func TestDecodeFailureLogsWarningWithFieldPathOnly(t *testing.T) {
	const secret = "super-secret-value"
	capture := decodingTool()
	registry := append(tools.Registry{capture}, tools.APITools(tools.Registry{capture})...)

	tests := []struct {
		name string
		call string
		args map[string]any
	}{
		{"direct", "create_experiment", map[string]any{"name": 12345, "description": secret}},
		{"via tool_call", "tool_call", map[string]any{"tool": "create_experiment", "input": map[string]any{"name": 12345, "description": secret}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			buf := captureLogs(t)
			result := callThroughSDK(t, registry, tc.call, tc.args)
			require.True(t, result.IsError)

			logged := warnings(t, buf)
			require.Len(t, logged, 1)
			record := logged[0]
			require.Equal(t, "WARN", record["level"])
			require.Equal(t, "create_experiment", record["mcp.tool.name"])
			require.Equal(t, capture.SchemaHash(), record["mcp.tool.schema_hash"])
			require.Equal(t, "name", record["mcp.tool.field"])
			require.NotContains(t, buf.String(), secret)
			require.NotContains(t, buf.String(), "12345")
		})
	}
}

func TestDecodeFailureWithUnknownFieldLogsFieldName(t *testing.T) {
	capture := decodingTool()
	buf := captureLogs(t)
	result := callThroughSDK(t, tools.Registry{capture}, "create_experiment", map[string]any{"bogus": "x"})
	require.True(t, result.IsError)

	logged := warnings(t, buf)
	require.Len(t, logged, 1)
	require.Equal(t, "bogus", logged[0]["mcp.tool.field"])
}

func TestNoDecodeWarningOnSuccessOrNonDecodeFailure(t *testing.T) {
	capture := decodingTool()
	buf := captureLogs(t)
	result := callThroughSDK(t, tools.Registry{capture}, "create_experiment", map[string]any{"name": "ok"})
	require.False(t, result.IsError)
	require.Empty(t, warnings(t, buf))

	// An unknown tool is a failure, but not a decode failure.
	buf = captureLogs(t)
	registry := tools.APITools(tools.Registry{capture})
	result = callThroughSDK(t, registry, "tool_call", map[string]any{"tool": "nope"})
	require.True(t, result.IsError)
	require.Empty(t, warnings(t, buf))
}
