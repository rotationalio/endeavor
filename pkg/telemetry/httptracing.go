package telemetry

import (
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/auth"
)

// EnrichHTTPSpanWithUserAttributesEnabled returns nil when telemetryEnabled is false;
// otherwise it returns middleware that calls c.Next first, then sets user attributes on
// the span from the request context (Authenticate runs inside Next).
// NOTE: Useful for tests that want to bypass calling [config.Get](), but
// [EnrichHTTPSpanWithUserAttributes] should be called in a production system so telemetry
// can be enabled or disabled in realtime.
func EnrichHTTPSpanWithUserAttributesEnabled(telemetryEnabled bool) gin.HandlerFunc {
	if !telemetryEnabled {
		return nil
	}
	return func(c *gin.Context) {
		c.Next()
		if span := trace.SpanFromContext(c.Request.Context()); span.IsRecording() {
			span.SetAttributes(UserAttributes(c)...)
		}
	}
}

// EnrichHTTPSpanWithUserAttributes returns middleware that calls c.Next first, then
// sets user attributes on the same span o11y started (Authenticate runs inside Next).
// Register it immediately after [Middleware] so SpanFromContext still sees that span.
func EnrichHTTPSpanWithUserAttributes() gin.HandlerFunc {
	return EnrichHTTPSpanWithUserAttributesEnabled(config.Get().Telemetry.Enabled)
}

// UserAttributes returns semconv user id plus user.type (custom; not in semconv) from
// gimlet claims, or no attributes if claims cannot be read.
func UserAttributes(c *gin.Context) []attribute.KeyValue {
	if claims, err := auth.GetClaims(c); err == nil {
		if subject, subjectID, err := claims.SubjectID(); err == nil {
			idAttr = semconv.UserID(subjectID.String())
			typeAttr = attribute.String("user.type", subject.String())
		}
		return []attribute.KeyValue{idAttr, typeAttr}
	}
	return []attribute.KeyValue{}
}
