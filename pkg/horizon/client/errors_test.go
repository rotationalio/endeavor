package client

import (
	"context"
	"errors"
	"strings"
	"testing"

	openaigo "github.com/openai/openai-go/v3"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// Verifies API errors retain their status code prefix.
func TestProviderErrorPrefixesOpenAIStatus(t *testing.T) {
	t.Parallel()

	got := newProviderError(&openaigo.Error{
		StatusCode: 422,
		Message:    "validation error: model is required",
	}, "catalog")

	require.EqualError(t, got, "catalog: 422: validation error: model is required")
}

// Verifies bounded output and full diagnostics.
func TestProviderErrorTruncatesReturnedMessage(t *testing.T) {
	t.Parallel()

	message := strings.Repeat("x", providerErrorLimit+20)
	got := newProviderError(errors.New(message), "generate")

	require.Len(t, got.Error(), providerErrorLimit)
	require.Equal(t, "generate: error: "+message, fullErrorString(got))
}

// Verifies 401 detection continues through wrapping.
func TestProviderErrorPreservesUnderlyingErrorForAuthDetection(t *testing.T) {
	t.Parallel()

	underlying := &openaigo.Error{StatusCode: 401, Message: "invalid API key"}
	got := newProviderError(underlying, "generate")

	require.True(t, authRequired(got))
	require.Equal(t, "generate: 401: invalid API key", got.Error())
}

// Verifies tracing retains the complete message.
func TestLogProviderErrorRecordsFullMessage(t *testing.T) {
	t.Parallel()

	rec := tracetest.NewSpanRecorder()
	tp := trace.NewTracerProvider(trace.WithSpanProcessor(rec))
	tr := tp.Tracer("test")
	ctx, span := tr.Start(context.Background(), "test")

	message := strings.Repeat("x", providerErrorLimit+20)
	logProviderError(ctx, newProviderError(errors.New(message), "generate"))
	span.End()

	ended := rec.Ended()
	require.Len(t, ended, 1)
	events := ended[0].Events()
	require.Len(t, events, 1)
	require.Equal(t, "horizon.provider.error", events[0].Name)
	require.Equal(t, "generate: error: "+message, events[0].Attributes[0].Value.AsString())
}
