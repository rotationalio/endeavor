package oauthhttp

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// Reports whether trusted configuration permits HTTP OAuth destinations.
func localOrigin(origin string) bool {
	parsed, err := url.Parse(strings.TrimSpace(origin))
	if err != nil {
		return false
	}
	host := strings.TrimSpace(parsed.Hostname())
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate())
}

// Validates one URL against the scheme rules captured by the policy.
func (p Policy) validate(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("oauth: invalid destination URL")
	}
	switch strings.ToLower(parsed.Scheme) {
	case "https":
		return nil
	case "http":
		if p.allowHTTP {
			return nil
		}
		return fmt.Errorf("oauth: HTTP destinations require a local Endeavor origin")
	default:
		return fmt.Errorf("oauth: unsupported destination scheme %q", parsed.Scheme)
	}
}

// A transport wrapper applies URL validation and optional response limits.
type policyTransport struct {
	base      http.RoundTripper
	policy    Policy
	limitBody bool
	bodyLimit int64
}

// Enforces destination and response-size policy for one request.
func (t *policyTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request == nil || request.URL == nil {
		return nil, fmt.Errorf("oauth: request URL is required")
	}
	if err := t.policy.validate(request.URL.String()); err != nil {
		return nil, err
	}
	response, err := t.base.RoundTrip(request)
	if err != nil || response == nil || !t.limitBody || response.Body == nil {
		return response, err
	}
	response.Body = &limitedReadCloser{
		Reader: io.LimitReader(response.Body, t.bodyLimit+1),
		Closer: response.Body,
		limit:  t.bodyLimit,
	}
	return response, nil
}

// A closing reader stops consumers after the configured OAuth response limit.
type limitedReadCloser struct {
	io.Reader
	io.Closer
	read  int64
	limit int64
}

// Returns a stable policy error when reading would exceed the body limit.
func (r *limitedReadCloser) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	r.read += int64(n)
	if r.read > r.limit {
		return 0, ErrResponseTooLarge
	}
	return n, err
}
