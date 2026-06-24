package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

type Telemetry struct {
	Name       string               // name for the span
	Action     string               // the span message when the operation is successful
	Attributes []attribute.KeyValue // additional attributes to add to the span
}

// All server handlers should implement this interface.
type HandlerFunc func(context.Context, *gin.Context) *errors.HTTPError

// Convert a server method into a gin handler function.
// TODO: put this in gimlet to share the handling with Quarterdeck etc.
func Handler(info Telemetry, handler HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set up the telemetry span.
		info.Attributes = append(info.Attributes, telemetry.UserAttributes(c)...)
		info.Attributes = append(info.Attributes, tracing.HTTPHandlerSpanAttrs(c)...)

		ctx, span := tracer.Start(c.Request.Context(), info.Name, trace.WithAttributes(info.Attributes...))
		defer span.End()

		// Execute the handler -- this is where all the API logic happens.
		err := handler(ctx, c)

		// Error handling code here.
		if err != nil {
			// Add the error to the context.
			// This will cause the logging middleware to record the error if it is enabled.
			c.Error(err)

			// Check if this is an HTMX request.
			if htmx.IsHTMXRequest(c) {
				c.JSON(err.Status, err.Reply)
			} else {
				// Perform content negotiation.
				// First determine the HTML template to use based on the status code.
				var template string
				switch err.Status {
				case http.StatusNotFound:
					template = "errors/status/404.html"
				case http.StatusMethodNotAllowed:
					template = "errors/status/405.html"
				default:
					template = "errors/status/500.html"
				}

				// Perform content negotiation.
				c.Negotiate(err.Status, gin.Negotiate{
					Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
					HTMLName: template,
					HTMLData: scene.New(c).Error(err),
					JSONData: err.Reply,
				})
			}
		}

		// Telemetry code for the error handling.
		if span.IsRecording() {
			if err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			} else {
				span.SetStatus(codes.Ok, info.Action)
			}
		}

	}
}
