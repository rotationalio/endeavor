package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"

	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

const (
	accept      = "application/json"
	acceptLang  = "en-US,en"
	contentType = "application/json; charset=utf-8"
)

// Returns the user agent string to include in HTTP requests.
func userAgent() string {
	return fmt.Sprintf("Endeavor Inference Client %s", pkg.Version(true))
}

// Create a new HTTP request object
func (c *OpenRouterV1) NewRequest(ctx context.Context, method, path string, options ...RequestOption) (req *http.Request, err error) {
	opts := &Options{}
	for _, opt := range options {
		if err = opt(opts); err != nil {
			return nil, err
		}
	}

	// Resolve the URL reference from the path
	url := c.endpoint.ResolveReference(&url.URL{Path: path})
	if opts.params != nil && len(*opts.params) > 0 {
		url.RawQuery = opts.params.Encode()
	}

	var body io.ReadWriter
	switch opts.data {
	case nil:
		body = nil
	default:
		body = &bytes.Buffer{}
		if err = json.NewEncoder(body).Encode(opts.data); err != nil {
			return nil, fmt.Errorf("failed to serialize request body to JSON: %w", err)
		}
	}

	// Create the http request
	if req, err = http.NewRequestWithContext(ctx, method, url.String(), body); err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set the necessary headers for the request.
	req.Header.Set("User-Agent", userAgent())
	req.Header.Set("Accept", accept)
	req.Header.Set("Accept-Language", acceptLang)
	req.Header.Set("Content-Type", contentType)

	// Add authorization header
	var accessToken string
	switch {
	case opts.accessToken != "":
		accessToken = opts.accessToken
	case c.creds != nil:
		if accessToken, err = c.creds.AccessToken(); err != nil {
			return nil, err
		}
	}
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	return req, nil
}

// Do executes an HTTP request, wraps the context with an OpenTelemetry client span
// (method and URL attributes), handles errors, and decodes a JSON body into data when provided.
func (c *OpenRouterV1) Do(req *http.Request, data any) (rep *http.Response, err error) {
	ctx := req.Context()
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "openrouter.http.client")
	defer func() { spanEnd("OpenRouter HTTP request completed", err) }()
	req = req.WithContext(ctx)

	span.SetAttributes(
		semconv.HTTPRequestMethodOriginal(req.Method),
		semconv.URLFull(req.URL.String()),
	)

	if rep, err = c.client.Do(req); err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer rep.Body.Close()

	span.SetAttributes(semconv.HTTPResponseStatusCode(rep.StatusCode))

	// Capture status errors
	if rep.StatusCode < 200 || rep.StatusCode >= 300 {
		errRep := &ErrorResponse{}
		if err = json.NewDecoder(rep.Body).Decode(errRep); err != nil {
			errRep.Details = ErrorDetails{
				Code:    rep.StatusCode,
				Message: http.StatusText(rep.StatusCode),
			}
		}

		return rep, AIError(errRep)
	}

	if data != nil && rep.StatusCode >= 200 && rep.StatusCode < 300 && rep.StatusCode != http.StatusNoContent {
		ct := rep.Header.Get("Content-Type")
		if ct != "" {
			mt, _, err := mime.ParseMediaType(ct)
			if err != nil {
				return nil, fmt.Errorf("malformed content-type header: %w", err)
			}

			if mt != accept {
				return nil, fmt.Errorf("unexpected content type: %q", mt)
			}
		}

		if err = json.NewDecoder(rep.Body).Decode(data); err != nil {
			return nil, fmt.Errorf("could not deserialize response data: %s", err)
		}
	}

	return rep, nil
}
