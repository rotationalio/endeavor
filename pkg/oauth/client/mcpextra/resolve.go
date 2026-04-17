// Package mcpextra wires OAuth discovery for MCP servers that do not advertise settings over HTTP.
// [go.rtnl.ai/endeavor/pkg/oauth/client] stops when lookups find nothing; here we infer what many
// MCP stacks do anyway: log in on the same site as the MCP URL (scheme + host only), with OAuth
// endpoints at /authorize, /token, and /register under that base.
package mcpextra

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	oauth "go.rtnl.ai/endeavor/pkg/oauth/client"
)

// -----------------------------------------------------------------------------
// Exported API
// -----------------------------------------------------------------------------

// ResolveOAuthContext discovers OAuth for an MCP endpoint. It uses [oauth.DiscoverOAuthRFC] first;
// when that finds no configuration, it applies the MCP fallbacks described in the package comment.
// When discovery already identified a login server but not its OAuth URLs, only the endpoint guess
// is applied (norm and issuer hints from discovery are kept).
func ResolveOAuthContext(ctx context.Context, endpoint string, hc *http.Client) (oauth.OAuthContext, error) {
	norm, prm, asm, err := oauth.DiscoverOAuthRFC(ctx, endpoint, hc)
	switch {
	case err == nil:
		return oauth.ComposeOAuthContext(ctx, norm, asm)

	// MCP fallback: nothing published for this MCP URL — same-origin login server, then real or guessed endpoints.
	case errors.Is(err, oauth.ErrProtectedResourceMetadataUnavailable):
		prm, err = syntheticPRM(norm)
		if err != nil {
			return oauth.OAuthContext{}, err
		}
		// Try a real metadata fetch for that origin; if the host is still silent, use /authorize, /token, /register.
		asm, err = fetchOrSyntheticASM(ctx, prm, hc)
		if err != nil {
			return oauth.OAuthContext{}, err
		}
		return oauth.ComposeOAuthContext(ctx, norm, asm)

	// MCP fallback: we know which host issues tokens but it did not publish OAuth URLs — guess the usual paths there.
	case errors.Is(err, oauth.ErrAuthorizationServerMetadataUnavailable):
		asm = syntheticASM(strings.TrimSpace(prm.AuthorizationServers[0]))
		return oauth.ComposeOAuthContext(ctx, norm, asm)

	default:
		return oauth.OAuthContext{}, err
	}
}

// -----------------------------------------------------------------------------
// MCP fallback helpers
// -----------------------------------------------------------------------------

// fetchOrSyntheticASM loads OAuth endpoint URLs for the chosen issuer when the server publishes them;
// if the issuer responds as if it has no such document, we fall back to issuer + /authorize, /token,
// and /register. Network, HTTP, and parse failures are returned as errors (not replaced by guesses).
func fetchOrSyntheticASM(ctx context.Context, prm *oauth.ProtectedResourceMetadata, hc *http.Client) (oauth.AuthServerMetadata, error) {
	iss := strings.TrimSpace(prm.AuthorizationServers[0])
	if iss == "" {
		return oauth.AuthServerMetadata{}, oauth.ErrNoAuthorizationServers
	}
	asm, err := oauth.FetchAuthorizationServerMetadata(ctx, iss, hc)
	if errors.Is(err, oauth.ErrAuthorizationServerMetadataUnavailable) {
		return syntheticASM(iss), nil
	}
	return asm, err
}

// syntheticPRM pairs the full MCP URL with a login-server base URL: strip path and query so
// https://example.com/anything/mcp implies logging in at https://example.com.
func syntheticPRM(norm string) (*oauth.ProtectedResourceMetadata, error) {
	u, err := url.Parse(norm)
	if err != nil {
		return nil, errors.Join(oauth.ErrParseResourceURL, err)
	}
	u.Path, u.RawQuery, u.Fragment = "", "", ""
	root := strings.TrimSuffix(u.String(), "/")
	return &oauth.ProtectedResourceMetadata{
		AuthorizationServers: []string{root},
		Resource:             norm,
	}, nil
}

// syntheticASM is the default OAuth layout under issuer: login, token, and client registration paths
// that MCP servers often use when they never expose a discovery document.
func syntheticASM(issuer string) oauth.AuthServerMetadata {
	base := strings.TrimSuffix(strings.TrimSpace(issuer), "/")
	return oauth.AuthServerMetadata{
		Issuer:                base,
		AuthorizationEndpoint: base + "/authorize",
		TokenEndpoint:         base + "/token",
		RegistrationEndpoint:  base + "/register",
	}
}
