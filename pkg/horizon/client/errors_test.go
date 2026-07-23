package client

import (
	"context"
	"errors"
	"net/http"
	"testing"

	openaigo "github.com/openai/openai-go/v3"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	horizonerrors "go.rtnl.ai/endeavor/pkg/horizon/errors"
)

// TestSafeErrorPreservesHTTPStatus verifies that OpenAI-style API errors are
// reduced to a safe "NNN StatusText" message without leaking response bodies.
func TestSafeErrorPreservesHTTPStatus(t *testing.T) {
	t.Parallel()

	apiErr := &openaigo.Error{StatusCode: http.StatusUnauthorized, Message: "Unauthorized"}
	got := safeError(context.Background(), apiErr, horizonerrors.ErrCatalogConnectivity)
	require.EqualError(t, got, "401 Unauthorized")
}

// TestSafeErrorReturnsFallbackForOpaqueErrors verifies that errors without an
// extractable HTTP status are replaced with the configured fallback sentinel.
func TestSafeErrorReturnsFallbackForOpaqueErrors(t *testing.T) {
	t.Parallel()

	inner := errors.New("dial tcp: connection refused")
	got := safeError(context.Background(), inner, horizonerrors.ErrCatalogConnectivity)
	require.ErrorIs(t, got, horizonerrors.ErrCatalogConnectivity)
}

// TestSafeErrorPassThroughNil verifies that a nil input error stays nil.
func TestSafeErrorPassThroughNil(t *testing.T) {
	t.Parallel()
	require.NoError(t, safeError(context.Background(), nil, horizonerrors.ErrCatalogConnectivity))
}

// TestSafeErrorRecordsSpanEventOnSanitize verifies that substituting a fallback
// error emits a horizon.provider.error.sanitized span event with both values.
func TestSafeErrorRecordsSpanEventOnSanitize(t *testing.T) {
	t.Parallel()

	rec := tracetest.NewSpanRecorder()
	tp := trace.NewTracerProvider(trace.WithSpanProcessor(rec))
	tr := tp.Tracer("test")
	ctx, span := tr.Start(context.Background(), "test")

	inner := errors.New("secret response body")
	got := safeError(ctx, inner, horizonerrors.ErrCatalogConnectivity)
	require.ErrorIs(t, got, horizonerrors.ErrCatalogConnectivity)
	span.End()

	ended := rec.Ended()
	require.Len(t, ended, 1)
	events := ended[0].Events()
	require.Len(t, events, 1)
	require.Equal(t, "horizon.provider.error.sanitized", events[0].Name)
}

// TestStatusFromErrorAuthRequired verifies that sanitized 401 errors map to
// types.StatusAuthRequired for provider status persistence.
func TestStatusFromErrorAuthRequired(t *testing.T) {
	t.Parallel()

	apiErr := &openaigo.Error{StatusCode: http.StatusUnauthorized, Message: "Unauthorized"}
	err := safeError(context.Background(), apiErr, horizonerrors.ErrCatalogConnectivity)
	require.Equal(t, types.StatusAuthRequired, StatusFromError(err))
}
