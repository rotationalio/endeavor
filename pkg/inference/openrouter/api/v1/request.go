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
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

const (
	accept      = "application/json"
	acceptLang  = "en-US,en"
	contentType = "application/json; charset=utf-8"
)

// userAgent is the User-Agent header value, including the Endeavor release version.
func userAgent() string {
	return fmt.Sprintf("Endeavor Inference Client %s", pkg.Version(true))
}

// NewRequest resolves method and path against the client endpoint, applies query params and
// options, and sets JSON Accept/Content-Type plus Bearer auth. Body data: []byte is sent raw;
// any other non-nil value is JSON-encoded.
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

	// If the data is a byte slice, use it as is. Otherwise, encode it to JSON.
	var body io.Reader
	if opts.data != nil {
		if data, ok := opts.data.([]byte); ok {
			body = bytes.NewReader(data)
		} else {
			buf := &bytes.Buffer{}
			if err = json.NewEncoder(buf).Encode(opts.data); err != nil {
				return nil, fmt.Errorf("failed to serialize request body to JSON: %w", err)
			}
			body = buf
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

// do performs the request under an OpenTelemetry span, reads the entire success body into raw,
// and unmarshals into dst when dst is non-nil and status is not 204 (JSON Content-Type is checked
// except for 204). Non-2xx responses decode the error body into AIError.
func (c *OpenRouterV1) do(req *http.Request, dst any) (raw []byte, err error) {
	// Trace this HTTP round-trip; span ends when the function returns (success or failure).
	ctx := req.Context()
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "openrouter.http.client",
		trace.WithAttributes(semconv.HTTPRequestMethodOriginal(req.Method), semconv.URLFull(req.URL.String())))
	defer func() { spanEnd("OpenRouter HTTP request completed", err) }()
	req = req.WithContext(ctx)

	// Send the request; transport errors return before any response body handling.
	var rep *http.Response
	if rep, err = c.client.Do(req); err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	span.SetAttributes(semconv.HTTPResponseStatusCode(rep.StatusCode))

	// Non-success: read and decode the API error payload, close the body, and surface AIError.
	if rep.StatusCode < 200 || rep.StatusCode >= 300 {
		defer rep.Body.Close()
		errRep := &ErrorResponse{}
		if decErr := json.NewDecoder(rep.Body).Decode(errRep); decErr != nil {
			errRep.Details = ErrorDetails{
				Code:    rep.StatusCode,
				Message: http.StatusText(rep.StatusCode),
			}
		}
		return nil, AIError(errRep)
	}
	defer rep.Body.Close()

	// Success with a body: if Content-Type is set, require application/json (204 may omit it).
	if rep.StatusCode != http.StatusNoContent {
		if ct := rep.Header.Get("Content-Type"); ct != "" {
			var (
				mt    string
				ctErr error
			)
			if mt, _, ctErr = mime.ParseMediaType(ct); ctErr != nil {
				return nil, fmt.Errorf("malformed content-type header: %w", ctErr)
			}
			if mt != accept {
				return nil, fmt.Errorf("unexpected content type: %q", mt)
			}
		}
	}

	// Buffer the full response for callers and for optional JSON decode into dst.
	if raw, err = io.ReadAll(rep.Body); err != nil {
		return nil, err
	}

	// When dst is set and there is JSON content, unmarshal into the caller's value.
	if dst != nil && rep.StatusCode != http.StatusNoContent {
		if err = json.Unmarshal(raw, dst); err != nil {
			return nil, fmt.Errorf("could not deserialize response data: %w", err)
		}
	}

	return raw, nil
}
