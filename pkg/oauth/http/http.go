// Package oauthhttp provides the outbound HTTP policy and clients used by
// OAuth control-plane and protected-resource requests.
//
// HTTPS destinations are always allowed. HTTP destinations are allowed only
// when the trusted Endeavor origin is localhost, loopback, or private. Protocol
// clients reject redirects, time out after RequestTimeout, and bound response
// bodies to ResponseLimit. Resource transports enforce only destination policy,
// while authenticated clients use a static token source so refresh remains
// coordinated by the parent OAuth manager.
//
// A typical manager configures both protocol and resource clients from the
// same trusted origin:
//
//	policy := oauthhttp.New("https://endeavor.example")
//	protocolClient := policy.ProtocolClient()
//	resourceClient := policy.AuthenticatedClient(token)
//
// A caller that already has a resource transport can wrap it directly:
//
//	transport := policy.ResourceTransport(existingTransport)
package oauthhttp

import (
	"errors"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

// Fixed OAuth protocol limits shared by discovery, registration, exchange, and
// refresh.
const (
	RequestTimeout   = 10 * time.Second
	BootstrapTimeout = 30 * time.Second
	ResponseLimit    = 1 << 20
)

// Stable policy failures returned to callers and tests.
var (
	ErrRedirect         = errors.New("oauth: redirects are disabled")
	ErrResponseTooLarge = errors.New("oauth: response exceeds size limit")
)

// Outbound URL policy derived from the trusted Endeavor origin.
type Policy struct {
	allowHTTP bool
}

// Derives outbound behavior from trusted application configuration rather
// than request headers.
func New(origin string) Policy {
	return Policy{allowHTTP: localOrigin(origin)}
}

// Accepts HTTPS globally and HTTP only for locally configured deployments.
func (p Policy) Validate(rawURL string) error {
	return p.validate(rawURL)
}

// Constructs the bounded, redirect-free client used for OAuth protocol calls.
func (p Policy) ProtocolClient() *http.Client {
	return protocolClient(p)
}

// Wraps a caller's transport with URL validation for protected-resource
// requests without imposing protocol response limits.
func (p Policy) ResourceTransport(base http.RoundTripper) http.RoundTripper {
	return resourceTransport(p, base)
}

// Constructs a protected-resource client with a static token source so it
// cannot refresh outside the manager's distributed lease.
func (p Policy) AuthenticatedClient(token *oauth2.Token) *http.Client {
	return authenticatedClient(p, token)
}
