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

	"github.com/rotationalio/endeavor/pkg"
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
func (c *OpenRouterV1) NewRequest(ctx context.Context, method, path string, data any, params *url.Values) (req *http.Request, err error) {
	// Resolve the URL reference from the path
	url := c.endpoint.ResolveReference(&url.URL{Path: path})
	if params != nil && len(*params) > 0 {
		url.RawQuery = params.Encode()
	}

	var body io.ReadWriter
	switch {
	case data == nil:
		body = nil
	default:
		body = &bytes.Buffer{}
		if err = json.NewEncoder(body).Encode(data); err != nil {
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
	if c.creds != nil {
		var token string
		if token, err = c.creds.AccessToken(); err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	return req, nil
}

// Execute an HTTP request against the server, perform error handling, and deserialize
// the response body into the specified struct.
func (c *OpenRouterV1) Do(req *http.Request, data any) (rep *http.Response, err error) {
	if rep, err = c.client.Do(req); err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer rep.Body.Close()

	// Capture status errors
	if rep.StatusCode < 200 || rep.StatusCode >= 300 {
		serr := &StatusError{
			StatusCode: rep.StatusCode,
		}

		if err = json.NewDecoder(rep.Body).Decode(&serr.Reply); err == nil {
			return rep, serr
		}

		serr.Reply = Reply{
			Success: false,
			Error:   http.StatusText(rep.StatusCode),
		}

		return rep, AIError(serr)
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
