/*
Package http is a thin wrapper around the standard net/http package to provide a default
http client and a telemetry transport. The telemetry transport is used to trace the http
requests and responses for full observability.
*/
package http

import (
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.opentelemetry.io/otel/trace"
)

var (
	tracer = otel.Tracer("go.rtnl.ai/endeavor/http")
)

// Because Endeavor is a long running service, we set a very long, but not zero timeout
// for all http requests. This ensures that Endeavor does not block forever when an
// individual request does not have a context or a timeout and really only serves as a
// backstop to ensure we don't do something silly.
const MaximumRequestTimeout = 768 * time.Second

// Default HTTP client to use for outgoing http requests.
// TODO: look for other places we're using the stdlib client and use this instead.
var DefaultClient = New()

// New creates a new http client with the default transport and timeout.
// TODO: can we add a cookie jar to our default client?
func New() *http.Client {
	return &http.Client{
		Transport:     &TelemetryTransport{transport: http.DefaultTransport},
		CheckRedirect: nil,
		Jar:           nil,
		Timeout:       MaximumRequestTimeout,
	}
}

type TelemetryTransport struct {
	transport http.RoundTripper
}

func (t *TelemetryTransport) RoundTrip(req *http.Request) (rep *http.Response, err error) {
	// Create the span for the http roundtrip.
	// NOTE: we're only performing simple http client tracing here (method and URL).
	_, span := tracer.Start(
		req.Context(),
		"http.roundtrip",
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.HTTPRequestMethodOriginal(req.Method),
			semconv.URLFull(req.URL.String()),
			semconv.HTTPRequestSize(int(req.ContentLength)),
		),
	)
	defer span.End()

	// Execute the http roundtrip.
	rep, err = t.transport.RoundTrip(req)

	// Record the status of the http roundtrip.
	if span.IsRecording() {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "errored")
		} else {
			span.SetAttributes(
				semconv.HTTPResponseStatusCode(rep.StatusCode),
				semconv.HTTPResponseSize(int(rep.ContentLength)),
			)
			span.SetStatus(codes.Ok, "completed")
		}
	}

	// Return the response.
	return rep, err
}
