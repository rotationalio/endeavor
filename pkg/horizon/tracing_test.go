package horizon_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	nooptrace "go.opentelemetry.io/otel/trace/noop"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/ulid"
)

// Verifies the tool loop emits an overall span and child spans for inference,
// tool discovery, and tool invocation.
func TestToolLoopTracing(t *testing.T) {
	t.Cleanup(horizon.ResetConfig)
	require.NoError(t, horizon.SetConfig(horizon.Config{
		RendererCacheSize: 1,
		MaxToolTurns:      1,
	}))

	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(recorder),
	)
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
		otel.SetTracerProvider(nooptrace.NewTracerProvider())
	})

	provider := &testCapabilityProvider{
		tools: []capabilities.ToolDefinition{{
			ToolID:        ulid.Make(),
			IntegrationID: ulid.Make(),
			Name:          "lookup",
		}},
		results: []capabilities.ToolResult{{
			Content: []capabilities.Content{{Type: "text", Text: "42"}},
		}},
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{
			Model:     "test-model",
			ToolCalls: []capabilities.ToolCall{{CallID: "call-1", Name: "lookup", Arguments: []byte(`{}`)}},
		},
		{
			Model:  "test-model",
			Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "42"}},
		},
	}}

	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	require.NoError(t, err)
	require.Equal(t, "42", result.Output)

	spans := recorder.Ended()
	names := make(map[string]int)
	for _, span := range spans {
		names[span.Name()]++
	}
	require.Equal(t, 1, names["horizon.inference_with_tools"])
	require.Equal(t, 2, names["horizon.inference"])
	require.Equal(t, 1, names["horizon.capability.list_tools"])
	require.Equal(t, 1, names["horizon.capability.invoke"])

	for _, span := range spans {
		if span.Name() == "horizon.capability.invoke" {
			require.Contains(t, span.Attributes(), attribute.String("horizon.tool_name", "lookup"))
			require.Contains(t, span.Attributes(), attribute.String("horizon.call_id", "call-1"))
			require.Contains(t, span.Attributes(), attribute.Bool("horizon.tool_error", false))
		}
	}
}
