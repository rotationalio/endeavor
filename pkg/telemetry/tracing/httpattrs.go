package tracing

import (
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
)

// HTTPHandlerSpanAttrs returns semconv http.route from Gin when the route template is
// known (after routing); otherwise nil.
func HTTPHandlerSpanAttrs(c *gin.Context) []attribute.KeyValue {
	if c == nil {
		return nil
	}
	route := c.FullPath()
	if route == "" {
		return nil
	}
	return []attribute.KeyValue{semconv.HTTPRoute(route)}
}
