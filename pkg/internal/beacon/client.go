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

	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/config"
	ehttp "go.rtnl.ai/endeavor/pkg/http"
)

// requestTimeout is the maximum duration for HTTP requests to Beacon.
const requestTimeout = 30 * time.Second

// Client is a client for the Beacon API.
type Client struct {
	endpoint   string // cached compass fixtures endpoint for this endeavor version
	username   string // for beacon's basic auth
	password   string // for beacon's basic auth
	httpClient *http.Client
}

// New creates a new beacon client.
func New(conf config.BeaconConfig) (*Client, error) {
	return NewWithHTTPClient(conf, ehttp.DefaultClient)
}

// NewWithHTTPClient creates a Beacon client with an injected HTTP client for tests.
func NewWithHTTPClient(conf config.BeaconConfig, httpClient *http.Client) (_ *Client, err error) {
	var baseURL *url.URL
	if baseURL, err = url.Parse(conf.URL); err != nil {
		return nil, err
	}
	if baseURL.Scheme == "" || baseURL.Host == "" {
		return nil, ErrIncompleteBaseURL
	}

	q := url.Values{}
	endeavorVersion, _, _ := strings.Cut(pkg.Version(false), "+") // eliminate the git hash
	q.Set("endeavor_version", endeavorVersion)
	if conf.CompassVersion != "" {
		// This version param should override endeavor_version for beacon's
		// compass fixture service; we keep both in case beacon needs endeavor's
		// version for some reason later.
		q.Set("version", conf.CompassVersion)
	}

	endpoint := baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/v1/compass"
	endpoint.RawQuery = q.Encode()
	endpoint.RawFragment = ""

	if httpClient == nil {
		httpClient = ehttp.DefaultClient
	}

	username, password := conf.GetBasicAuth()
	return &Client{
		endpoint:   endpoint.String(),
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

	// Create an HTTP GET request with the configured context.
	var req *http.Request
	if req, err = http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint, nil); err != nil {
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
