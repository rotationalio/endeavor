package server

// These tests call quarterdeckProxyRewrite directly: QuarterdeckProxy uses sync.Once,
// so the gin handler cannot be reconfigured per test run.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
)

// prepareProxyRequestOut matches what net/http/httputil.ReverseProxy does to the
// outbound clone right before Rewrite: it strips forwarding headers so Rewrite can
// repopulate them via SetXForwarded (see ReverseProxy.ServeHTTP).
func prepareProxyRequestOut(in *http.Request) *http.Request {
	out := in.Clone(context.Background())
	out.Header.Del("Forwarded")
	out.Header.Del("X-Forwarded-For")
	out.Header.Del("X-Forwarded-Host")
	out.Header.Del("X-Forwarded-Proto")
	return out
}

// TestQuarterdeckProxyRewrite asserts URL rewriting to the Quarterdeck origin, Origin for
// CSRF, and X-Forwarded-* headers (prior chain plus client IP from RemoteAddr).
func TestQuarterdeckProxyRewrite(t *testing.T) {
	proxyURL := &url.URL{Scheme: "https", Host: "quarterdeck.example.com"}

	in := httptest.NewRequest(http.MethodPost, "http://localhost:8080/v1/oauth/authenticate?next=%2Fapp", nil)
	in.RemoteAddr = "203.0.113.1:4242"
	in.Header.Set("X-Forwarded-For", "198.51.100.2")

	out := prepareProxyRequestOut(in)
	quarterdeckProxyRewrite(proxyURL)(&httputil.ProxyRequest{In: in, Out: out})

	// httputil.ProxyRequest.SetURL: scheme/host from proxyURL; path and query from the inbound URL.
	want := "https://quarterdeck.example.com/v1/oauth/authenticate?next=%2Fapp"
	if got := out.URL.String(); got != want {
		t.Fatalf("rewritten URL: got %q, want %q", got, want)
	}

	// Required for Quarterdeck CSRF checks against the auth service origin.
	if got := out.Header.Get("Origin"); got != "https://quarterdeck.example.com" {
		t.Errorf("Origin: got %q, want %q", got, "https://quarterdeck.example.com")
	}

	// Copy inbound X-Forwarded-For onto Out, then SetXForwarded appends RemoteAddr (see proxy.go).
	if got := out.Header.Get("X-Forwarded-For"); got != "198.51.100.2, 203.0.113.1" {
		t.Errorf("X-Forwarded-For: got %q, want %q", got, "198.51.100.2, 203.0.113.1")
	}

	// SetXForwarded uses the inbound Host (here, the Endeavor listener).
	if got := out.Header.Get("X-Forwarded-Host"); got != "localhost:8080" {
		t.Errorf("X-Forwarded-Host: got %q, want %q", got, "localhost:8080")
	}

	// Inbound request was HTTP (no TLS on the test request).
	if got := out.Header.Get("X-Forwarded-Proto"); got != "http" {
		t.Errorf("X-Forwarded-Proto: got %q, want %q", got, "http")
	}
}

// TestQuarterdeckProxyRewrite_preservesRequestPathAndMethod ensures the proxy retargets
// the upstream host only; the request line (method, path) stays aligned with the client.
func TestQuarterdeckProxyRewrite_preservesRequestPathAndMethod(t *testing.T) {
	proxyURL := &url.URL{Scheme: "https", Host: "qd.internal"}

	in := httptest.NewRequest(http.MethodDelete, "http://api.example/v1/users/user-uuid-123", nil)
	in.RemoteAddr = "[::1]:9999"
	out := prepareProxyRequestOut(in)

	quarterdeckProxyRewrite(proxyURL)(&httputil.ProxyRequest{In: in, Out: out})

	if out.Method != http.MethodDelete {
		t.Errorf("method: got %q, want DELETE", out.Method)
	}
	if got := out.URL.Path; got != "/v1/users/user-uuid-123" {
		t.Errorf("path: got %q, want /v1/users/user-uuid-123", got)
	}
}
