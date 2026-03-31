package tracing_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// TestHTTPHandlerSpanAttrs_nilContext returns nil without panicking.
func TestHTTPHandlerSpanAttrs_nilContext(t *testing.T) {
	require.Nil(t, tracing.HTTPHandlerSpanAttrs(nil))
}

// TestHTTPHandlerSpanAttrs_noRouteTemplate returns nil when Gin has not matched a route
// (FullPath empty), e.g. before routing or 404 without template.
func TestHTTPHandlerSpanAttrs_noRouteTemplate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	require.Nil(t, tracing.HTTPHandlerSpanAttrs(c))
}

// TestHTTPHandlerSpanAttrs_afterRouting returns semconv http.route for the matched pattern.
func TestHTTPHandlerSpanAttrs_afterRouting(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var attrs []attribute.KeyValue
	r := gin.New()
	r.GET("/api/agents/:id", func(c *gin.Context) {
		attrs = tracing.HTTPHandlerSpanAttrs(c)
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/agents/ulid", nil))
	require.Len(t, attrs, 1)
	require.Equal(t, semconv.HTTPRoute("/api/agents/:id"), attrs[0])
}
