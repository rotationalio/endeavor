package server

import (
	"context"
	"net/http"
	"strings"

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

// All server handlers should implement this interface.
type HandlerFunc func(context.Context, *gin.Context) *errors.HTTPError

// Convert a server method into a gin handler function.
// All server handlers should implement HanderFunc to ensure that we are handling
// all errors consistently and that our tracing methodology is consistent.
//
// TODO: put this in gimlet to share the handling with Quarterdeck etc.
func Handler(name string, handler HandlerFunc, attrs ...attribute.KeyValue) gin.HandlerFunc {
	// This is a developer error so we panic to fail tests immediately.
	if !strings.HasPrefix(name, "api.") && !strings.HasPrefix(name, "ui.") {
		panic("handler name must start with api. or ui. and include the version")
	}

	return func(c *gin.Context) {
		// Set up the telemetry span.
		attrs = append(attrs, telemetry.UserAttributes(c)...)
		attrs = append(attrs, tracing.HTTPHandlerSpanAttrs(c)...)

		ctx, span := tracer.Start(c.Request.Context(), name, trace.WithAttributes(attrs...))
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
				span.SetStatus(codes.Error, name+" failed")
			} else {
				// NOTE: the action is based on the request type and not the actual
				// handling logic. So long as the below logic mirrors the handling
				// logic in the handler, the action will be correct.
				//
				// TODO: should we remove this and just say "successful"? E.g. is it a performance hit to do this without any benefit to telemetry?
				var action string
				if htmx.IsHTMXRequest(c) {
					action = name + " htmx response"
				} else if binding.Default(c.Request.Method, c.ContentType()).Name() == binding.MIMEJSON {
					action = name + " json response"
				} else {
					action = name + " page rendered"
				}

				span.SetStatus(codes.Ok, action)
			}
		}
	}
}
