// Package beacon provides an HTTP client and background scheduling to keep Endeavor's
// Horizon task fixture zip in sync with a Beacon Compass service.
package beacon

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/config"
	ehttp "go.rtnl.ai/endeavor/pkg/http"
)

const (
	// requestTimeout is the maximum duration for HTTP requests to Beacon.
	requestTimeout = 30 * time.Second
	// this is the last compatible version of compass for endeavor v0.37.0
	compassFixtureVersion = "0.33.0"
)

// Client is a client for the Beacon API.
type Client struct {
	baseURL    *url.URL
	username   string
	password   string
	httpClient *http.Client
}

// New creates a new beacon client.
func New(conf config.BeaconConfig) (*Client, error) {
	return NewWithHTTPClient(conf, ehttp.DefaultClient)
}

// NewWithHTTPClient creates a Beacon client with an injected HTTP client for tests.
func NewWithHTTPClient(conf config.BeaconConfig, httpClient *http.Client) (_ *Client, err error) {
	var baseURL *url.URL
	if baseURL, err = url.Parse(conf.BeaconURL); err != nil {
		return nil, err
	}
	if baseURL.Scheme == "" || baseURL.Host == "" {
		return nil, ErrIncompleteBaseURL
	}

	if httpClient == nil {
		httpClient = ehttp.DefaultClient
	}

	username, password := conf.GetBasicAuth()
	return &Client{
		baseURL:    baseURL,
		username:   username,
		password:   password,
		httpClient: httpClient,
	}, nil
}

// FetchCompassFixtures fetches the latest Compass fixture archive from Beacon
// and returns the contents.
func (c *Client) FetchCompassFixtures(ctx context.Context) (_ []byte, err error) {
	// Return error if the Beacon client is nil.
	if c == nil {
		return nil, ErrNilClient
	}

	// Set a timeout for the HTTP request context.
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	// Build the request URL for the /v1/compass endpoint.
	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/v1/compass"
	endpoint.RawQuery = url.Values{"version": []string{compassFixtureVersion}}.Encode()
	endpoint.Fragment = ""

	// Create an HTTP GET request with the configured context.
	var req *http.Request
	if req, err = http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil); err != nil {
		return nil, err
	}

	// Attach Basic Auth if credentials are provided.
	if c.username != "" || c.password != "" {
		req.SetBasicAuth(c.username, c.password)
	}

	// Issue the HTTP request.
	var rep *http.Response
	if rep, err = c.httpClient.Do(req); err != nil {
		return nil, err
	}
	defer rep.Body.Close()

	// Return a custom error for non-2xx responses.
	if rep.StatusCode < http.StatusOK || rep.StatusCode >= http.StatusMultipleChoices {
		return nil, &HTTPFetchError{StatusCode: rep.StatusCode, Status: rep.Status}
	}

	// Read and return the response body.
	return io.ReadAll(rep.Body)
}
