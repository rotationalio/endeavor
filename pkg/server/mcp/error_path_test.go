package mcp_test

import (
	"context"
	"encoding/json"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.rtnl.ai/endeavor/pkg/server/mcp"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
)

// Checks direct and generic API calls share safe decoder errors and trace details.
func TestDirectAndWrappedCallsShareFailureDetails(t *testing.T) {
	// Capture spans so the test can compare the shared failure event, not just the response.
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	mcp.UseTracerForTest(t, provider)
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })

	// Build both direct and "tool_call" endpoints from the same tool definition.
	registry := tools.Registry{tools.CreateAgentTool(nil)}
	direct, err := mcp.NewServerForTest(registry, nil)
	require.NoError(t, err)
	wrapped, err := mcp.NewServerForTest(nil, registry)
	require.NoError(t, err)

	// Send the same bad inner-tool arguments directly and through "tool_call".
	arguments := json.RawMessage(`{"name":12,"description":"description"}`)
	directResult, err := direct.CallToolForTest(context.Background(), tools.CreateAgentToolName, arguments)
	require.NoError(t, err)
	wrappedResult, err := wrapped.CallToolForTest(context.Background(), tools.ToolCallToolName,
		json.RawMessage(`{"tool":"create_agent","input":{"name":12,"description":"description"}}`))
	require.NoError(t, err)

	// The user-facing error must match across endpoints.
	require.True(t, directResult.IsError)
	require.True(t, wrappedResult.IsError)
	require.Equal(t, resultMessage(t, directResult), resultMessage(t, wrappedResult))
	require.Equal(t, "invalid tool arguments: field name must be a string", resultMessage(t, directResult))

	// Compare selected-tool identity, error details, schema, and endpoint attribution.
	spans := recorder.Ended()
	require.Len(t, spans, 2)
	directEvent := failureEvent(t, spans[0])
	wrappedEvent := failureEvent(t, spans[1])
	directAttrs := attributeMap(directEvent.Attributes)
	wrappedAttrs := attributeMap(wrappedEvent.Attributes)

	require.Equal(t, "create_agent", directAttrs["mcp.tool.name"].AsString())
	require.Equal(t, "create_agent", wrappedAttrs["mcp.tool.name"].AsString())
	require.Equal(t, directAttrs["mcp.tool.input_schema.hash"].AsString(), wrappedAttrs["mcp.tool.input_schema.hash"].AsString())
	require.Equal(t, tools.OutcomeInvalidArgs, directAttrs["mcp.tool.error.outcome"].AsString())
	require.Equal(t, tools.OutcomeInvalidArgs, wrappedAttrs["mcp.tool.error.outcome"].AsString())
	require.Equal(t, directAttrs["mcp.tool.input.error_category"].AsString(), wrappedAttrs["mcp.tool.input.error_category"].AsString())
	require.Equal(t, directAttrs["mcp.tool.input.error_field"].AsString(), wrappedAttrs["mcp.tool.input.error_field"].AsString())
	require.Equal(t, tools.CategoryWrongType, wrappedAttrs["mcp.tool.input.error_category"].AsString())
	require.Equal(t, "name", wrappedAttrs["mcp.tool.input.error_field"].AsString())
	require.Equal(t, "/mcp", directAttrs["mcp.endpoint"].AsString())
	require.Equal(t, "/mcp/api", wrappedAttrs["mcp.endpoint"].AsString())
	directSpanAttrs := attributeMap(spans[0].Attributes())
	wrappedSpanAttrs := attributeMap(spans[1].Attributes())
	require.Equal(t, "/mcp", directSpanAttrs["mcp.endpoint"].AsString())
	require.Equal(t, "/mcp/api", wrappedSpanAttrs["mcp.endpoint"].AsString())
}

// Checks both endpoints count actual tool executions, with help on its own series.
func TestMetricsCountDirectAndWrappedToolsAndToolHelp(t *testing.T) {
	// Isolate metric instruments so the test can inspect exact call dimensions.
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	previousProvider := otel.GetMeterProvider()
	otel.SetMeterProvider(provider)
	t.Cleanup(func() {
		otel.SetMeterProvider(previousProvider)
		_ = provider.Shutdown(context.Background())
	})
	require.NoError(t, mcp.InitializeToolMetricsForTest(t))

	// Use a lightweight handler so all calls can complete without store access.
	postCalls := 0
	status := tools.Tool{
		Name: tools.StatusToolName, Description: "status",
		InputSchema: json.RawMessage(`{"type":"object"}`),
		Behavior:    tools.Behavior{ReadOnly: true},
		Handler: func(context.Context, json.RawMessage) (json.RawMessage, error) {
			return json.RawMessage(`{"ok":true}`), nil
		},
		After: func(context.Context, json.RawMessage) error {
			postCalls++
			return nil
		},
	}
	registry := tools.Registry{status}
	direct, err := mcp.NewServerForTest(registry, nil)
	require.NoError(t, err)
	wrapped, err := mcp.NewServerForTest(nil, registry)
	require.NoError(t, err)

	// Exercise direct and wrapped calls, help, and an unresolved wrapper.
	_, err = direct.CallToolForTest(context.Background(), tools.StatusToolName, json.RawMessage(`{}`))
	require.NoError(t, err)
	result, err := wrapped.CallToolForTest(context.Background(), tools.ToolCallToolName,
		json.RawMessage(`{"tool":"status","input":{}}`))
	require.NoError(t, err)
	require.False(t, result.IsError)
	require.JSONEq(t, `{"tool":"status","result":{"ok":true}}`, resultMessage(t, result))
	require.Equal(t, 2, postCalls)
	_, err = wrapped.CallToolForTest(context.Background(), tools.ToolHelpToolName, json.RawMessage(`{}`))
	require.NoError(t, err)
	_, err = wrapped.CallToolForTest(context.Background(), tools.ToolCallToolName,
		json.RawMessage(`{"tool":"missing_tool","input":{}}`))
	require.NoError(t, err)

	// The endpoint dimension distinguishes server paths while retaining canonical tool names.
	var collected metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(context.Background(), &collected))
	var calls metricdata.Sum[int64]
	found := false
	for _, scope := range collected.ScopeMetrics {
		for _, instrument := range scope.Metrics {
			if instrument.Name == attrs.Namespace+"mcp.server.tool.calls" {
				calls, found = instrument.Data.(metricdata.Sum[int64])
			}
			if instrument.Name == attrs.Namespace+"mcp.server.tool.input_bytes" ||
				instrument.Name == attrs.Namespace+"mcp.server.tool.output_bytes" {
				for _, point := range instrument.Data.(metricdata.Histogram[int64]).DataPoints {
					values := attributeMap(point.Attributes.ToSlice())
					if values["endeavor.mcp.tool.name"].AsString() == "status" {
						require.EqualValues(t, 1, point.Count)
						if instrument.Name == attrs.Namespace+"mcp.server.tool.input_bytes" {
							require.EqualValues(t, len(`{}`), point.Sum)
						} else {
							require.EqualValues(t, len(`{"ok":true}`), point.Sum)
						}
					}
				}
			}
		}
	}
	require.True(t, found)
	require.Len(t, calls.DataPoints, 3)
	got := make(map[string]map[string]int64, len(calls.DataPoints))
	for _, point := range calls.DataPoints {
		values := attributeMap(point.Attributes.ToSlice())
		name := values["endeavor.mcp.tool.name"].AsString()
		endpoint := values["endeavor.mcp.endpoint"].AsString()
		require.NotEmpty(t, endpoint)
		if got[name] == nil {
			got[name] = make(map[string]int64)
		}
		got[name][endpoint] = point.Value
	}
	require.Equal(t, map[string]map[string]int64{
		"status":    {"/mcp": 1, "/mcp/api": 1},
		"tool_help": {"/mcp/api": 1},
	}, got)
}

// Checks the adapter returns a stable failure for wrapper errors before selection.
func TestUnresolvedWrappedCallUsesWrapperFailureDetails(t *testing.T) {
	// Capture failures that occur before any inner handler can record a call.
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	mcp.UseTracerForTest(t, provider)
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
	server, err := mcp.NewServerForTest(nil, tools.Registry{tools.CreateAgentTool(nil)})
	require.NoError(t, err)

	tests := []struct {
		name    string
		input   string
		outcome string
	}{
		{"unknown tool", `{"tool":"missing_tool","input":{}}`, tools.OutcomeNotFound},
		{"bad wrapper", `{"tool":42}`, tools.OutcomeInvalidArgs},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := server.CallToolForTest(context.Background(), tools.ToolCallToolName, json.RawMessage(tt.input))
			require.NoError(t, err)
			require.True(t, result.IsError)

			// Each wrapper failure gets one span and the same safe outcome attributes.
			spans := recorder.Ended()
			require.Len(t, spans, i+1)
			event := failureEvent(t, spans[i])
			attributes := attributeMap(event.Attributes)
			require.Equal(t, "tool_call", attributes["mcp.tool.name"].AsString())
			require.Equal(t, tt.outcome, attributes["mcp.tool.error.outcome"].AsString())
			require.Equal(t, "/mcp/api", attributes["mcp.endpoint"].AsString())
		})
	}
}

// Returns the text payload from an MCP tool error result.
func resultMessage(t *testing.T, result *sdk.CallToolResult) string {
	t.Helper()
	require.NotEmpty(t, result.Content)
	content, ok := result.Content[0].(*sdk.TextContent)
	require.True(t, ok)
	return content.Text
}

// Returns the failure event emitted by the given span.
func failureEvent(t *testing.T, span sdktrace.ReadOnlySpan) sdktrace.Event {
	t.Helper()
	for _, event := range span.Events() {
		if event.Name == "mcp.tool.execution.failed" {
			return event
		}
	}
	t.Fatalf("span %q did not record a failure event", span.Name())
	return sdktrace.Event{}
}

// Converts trace and metric attributes to a map for concise assertions.
func attributeMap(attributes []attribute.KeyValue) map[string]attribute.Value {
	values := make(map[string]attribute.Value, len(attributes))
	for _, item := range attributes {
		values[string(item.Key)] = item.Value
	}
	return values
}
