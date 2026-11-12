package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth"
)

// Holds instruments registered at startup and read by concurrent tool handlers.
var toolMetrics struct {
	sync.RWMutex
	calls        metric.Int64Counter
	duration     metric.Float64Histogram
	inputLength  metric.Int64Histogram
	outputLength metric.Int64Histogram
}

// Registers a shared call counter and duration and payload-size histograms.
// The tool-name attribute distinguishes calls for each exposed tool.
func initializeToolMetrics() error {
	meter := otel.Meter("go.rtnl.ai/endeavor/pkg/server/mcp")
	calls, err := meter.Int64Counter(attrs.Namespace+"mcp.server.tool.calls",
		metric.WithDescription("Number of Endeavor MCP server tool calls."),
		metric.WithUnit("{call}"),
	)
	if err != nil {
		return fmt.Errorf("initialize MCP tool calls counter: %w", err)
	}

	// Fine-grained subsecond buckets improve quantile estimates for typical calls.
	duration, err := meter.Float64Histogram(attrs.Namespace+"mcp.server.tool.duration",
		metric.WithDescription("Duration of Endeavor MCP server tool calls."),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(
			0.0005, 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1,
			0.25, 0.5, 1, 2.5, 5, 10, 30,
		),
	)
	if err != nil {
		return fmt.Errorf("initialize MCP tool duration histogram: %w", err)
	}

	inputLength, err := meter.Int64Histogram(attrs.Namespace+"mcp.server.tool.input_bytes",
		metric.WithDescription("Size of Endeavor MCP server tool call arguments."),
		metric.WithUnit("By"),
	)
	if err != nil {
		return fmt.Errorf("initialize MCP tool input size histogram: %w", err)
	}

	outputLength, err := meter.Int64Histogram(attrs.Namespace+"mcp.server.tool.output_bytes",
		metric.WithDescription("Size of Endeavor MCP server tool call results."),
		metric.WithUnit("By"),
	)
	if err != nil {
		return fmt.Errorf("initialize MCP tool output size histogram: %w", err)
	}

	toolMetrics.Lock()
	toolMetrics.calls = calls
	toolMetrics.duration = duration
	toolMetrics.inputLength = inputLength
	toolMetrics.outputLength = outputLength
	toolMetrics.Unlock()
	return nil
}

// Records one call using the delegated tool name and payload when the generic
// API endpoint is used. Payload contents are never emitted.
func recordToolCall(ctx context.Context, tool tools.Tool, input, output json.RawMessage, success bool, duration time.Duration) {
	name, input, output := toolCallMetricValues(tool, input, output)

	toolMetrics.RLock()
	calls := toolMetrics.calls
	callDuration := toolMetrics.duration
	inputLength := toolMetrics.inputLength
	outputLength := toolMetrics.outputLength
	toolMetrics.RUnlock()

	options := metric.WithAttributeSet(attribute.NewSet(toolCallAttributes(ctx, name, success)...))
	if calls != nil {
		calls.Add(ctx, 1, options)
	}
	if callDuration != nil {
		callDuration.Record(ctx, duration.Seconds(), options)
	}
	if inputLength != nil {
		inputLength.Record(ctx, int64(len(input)), options)
	}
	if outputLength != nil {
		outputLength.Record(ctx, int64(len(output)), options)
	}
}

// Generic API calls measure the selected tool's payloads rather than the wrapper JSON.
func toolCallMetricValues(tool tools.Tool, input, output json.RawMessage) (tools.Name, json.RawMessage, json.RawMessage) {
	if tool.Name != tools.ToolCallToolName {
		return tool.Name, input, output
	}

	var request tools.ToolCallInput
	if err := json.Unmarshal(input, &request); err != nil {
		return tool.Name, input, output
	}
	name, err := tools.ParseName(request.Tool)
	if err != nil || name == tools.ToolCallToolName || name == tools.ToolHelpToolName {
		return tool.Name, input, output
	}

	arguments := request.Input
	if len(arguments) == 0 {
		arguments = json.RawMessage(`{}`)
	}

	var response tools.ToolCallOutput
	if json.Unmarshal(output, &response) == nil && response.Tool == string(name) {
		output = response.Result
	}
	return name, arguments, output
}

// Adds consistent tool, outcome, and caller dimensions. The service instance ID
// is inherited from the OpenTelemetry resource.
func toolCallAttributes(ctx context.Context, name tools.Name, success bool) []attribute.KeyValue {
	attributes := []attribute.KeyValue{
		attrs.String("mcp.tool.name", string(name)),
		attrs.Bool("mcp.tool.success", success),
	}

	value, ok := gimlet.Get(ctx, gimlet.KeyUserClaims)
	claims, valid := value.(*auth.Claims)
	if !ok || !valid || claims == nil {
		return attributes
	}

	subject, id, err := claims.SubjectID()
	if err != nil || id.IsZero() {
		return attributes
	}

	// API-key claims identify the key itself, so keep its ID separate from user IDs.
	switch subject {
	case auth.SubjectUser:
		attributes = append(attributes, attrs.String("user.id", id.String()))
	case auth.SubjectAPIKey:
		attributes = append(attributes, attrs.String("api_key.id", id.String()))
	}
	return attributes
}
