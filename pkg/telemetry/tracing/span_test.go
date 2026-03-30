package tracing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

func TestEndeavorString_keyAndValue(t *testing.T) {
	kv := tracing.EndeavorString("task.id", "abc")
	require.Equal(t, "endeavor.task.id", string(kv.Key))
	require.Equal(t, "abc", kv.Value.AsString())
}

func TestEndeavorInt_keyAndValue(t *testing.T) {
	kv := tracing.EndeavorInt("mcp.prompts.count", 3)
	require.Equal(t, "endeavor.mcp.prompts.count", string(kv.Key))
	require.Equal(t, int64(3), kv.Value.AsInt64())
}

func TestEndeavorInt64_keyAndValue(t *testing.T) {
	kv := tracing.EndeavorInt64("blob.size_bytes", 99)
	require.Equal(t, "endeavor.blob.size_bytes", string(kv.Key))
	require.Equal(t, int64(99), kv.Value.AsInt64())
}

func TestEndeavorBool_keyAndValue(t *testing.T) {
	kv := tracing.EndeavorBool("inference.models.cache_hit", true)
	require.Equal(t, "endeavor.inference.models.cache_hit", string(kv.Key))
	require.True(t, kv.Value.AsBool())
}

func TestStartSpan_endWithNilError(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	tr := tp.Tracer("test")

	_, _, end := tracing.StartSpan(context.Background(), tr, "operation")
	end("completed", nil)

	ended := sr.Ended()
	require.Len(t, ended, 1)
	st := ended[0].Status()
	require.Equal(t, codes.Ok, st.Code)
	require.Empty(t, ended[0].Events())
}

func TestStartSpan_endWithError(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	tr := tp.Tracer("test")

	_, _, end := tracing.StartSpan(context.Background(), tr, "operation")
	testErr := errors.New("upstream failure")
	end("should be ignored", testErr)

	ended := sr.Ended()
	require.Len(t, ended, 1)
	st := ended[0].Status()
	require.Equal(t, codes.Error, st.Code)
	require.Equal(t, testErr.Error(), st.Description)
	require.NotEmpty(t, ended[0].Events(), "RecordError should add an event")
}
