// Tests for HTTP request span user attributes (telemetry.UserAttributes and
// EnrichHTTPSpanWithUserAttributes*).
package telemetry_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/ulid"
)

// --- UserAttributes ------------------------------------------------------------

// TestUserAttributes_noClaims verifies default "unknown" user id and type when the Gin
// context has no gimlet claims (typical unauthenticated request).
func TestUserAttributes_noClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	attrs := telemetry.UserAttributes(c)
	require.Len(t, attrs, 2)
	require.Equal(t, semconv.UserID("unknown"), attrs[0])
	require.Equal(t, "unknown", attrs[1].Value.AsString())
}

// TestUserAttributes_authenticatedLikeMiddleware verifies semconv user id and
// user.type are derived from valid gimlet auth claims (same shape as after auth middleware).
func TestUserAttributes_authenticatedLikeMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	id := ulid.Make()
	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, id)
	gimlet.Set(c, gimlet.KeyUserClaims, claims)

	attrs := telemetry.UserAttributes(c)
	require.Len(t, attrs, 2)
	require.Equal(t, semconv.UserID(id.String()), attrs[0])
	require.Equal(t, auth.SubjectUser.String(), attrs[1].Value.AsString())
}

// TestUserAttributes_wrongTypeInContext verifies GetClaims failure (wrong type in context)
// falls back to unknown user attributes without panicking.
func TestUserAttributes_wrongTypeInContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	gimlet.Set(c, gimlet.KeyUserClaims, "not-claims")

	attrs := telemetry.UserAttributes(c)
	require.Len(t, attrs, 2)
	require.Equal(t, semconv.UserID("unknown"), attrs[0])
}

// --- EnrichHTTPSpanWithUserAttributes ------------------------------------------

// TestEnrichHTTPSpanWithUserAttributes_disabled verifies the enabled-flag variant returns
// nil when telemetry is disabled (routers omit the middleware).
func TestEnrichHTTPSpanWithUserAttributes_disabled(t *testing.T) {
	require.Nil(t, telemetry.EnrichHTTPSpanWithUserAttributesEnabled(false))
}

// TestEnrichHTTPSpanWithUserAttributes_setsUserOnRecordingSpan runs the enabled middleware
// against a request context that already carries a recording span and checks attributes
// are applied to that span after c.Next().
func TestEnrichHTTPSpanWithUserAttributes_setsUserOnRecordingSpan(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	otelTr := tp.Tracer("test")

	ctx, span := otelTr.Start(context.Background(), "http.request")
	id := ulid.Make()
	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, id)
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	gimlet.Set(c, gimlet.KeyUserClaims, claims)

	mw := telemetry.EnrichHTTPSpanWithUserAttributesEnabled(true)
	require.NotNil(t, mw)
	mw(c)
	span.End()

	ended := sr.Ended()
	require.Len(t, ended, 1)
	attrs := ended[0].Attributes()
	val, ok := attrByKey(attrs, string(semconv.UserIDKey))
	require.True(t, ok, "expected user.id on span")
	require.Equal(t, id.String(), val.AsString())
}

func attrByKey(attrs []attribute.KeyValue, key string) (attribute.Value, bool) {
	for _, kv := range attrs {
		if string(kv.Key) == key {
			return kv.Value, true
		}
	}
	return attribute.Value{}, false
}
