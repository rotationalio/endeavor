// Package client is an OAuth 2.0 client: RFC 9728 + 8414 discovery, RFC 7591 DCR, auth code + PKCE + optional `resource`
// (`authcode` subpackage), in-process `state` wait (`wait`), optional Gin callback (`callbacks`).
// Callers own HTTP routes and product-specific wiring.
//
// ## Features
//
// Exported APIs by import path:
//
// ### go.rtnl.ai/endeavor/pkg/oauth/client
//
//   - [`ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ResolveOAuthContext) — RFC 9728 + RFC 8414 discovery only (strict; no MCP fallbacks).
//   - [`DiscoverOAuthRFC`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#DiscoverOAuthRFC) / [`FetchAuthorizationServerMetadata`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#FetchAuthorizationServerMetadata) / [`ComposeOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ComposeOAuthContext) — staged RFC discovery and composition (for custom callers and for `mcpextra`).
//   - [`RegisterWithDCR`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#RegisterWithDCR) — single dynamic client registration POST (RFC 7591).
//   - [`RegistrationStore`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#RegistrationStore) — in-memory `client_id` lookup per [`ServiceKey`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ServiceKey), with optional DCR on first use.
//   - [`RedirectURL`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#RedirectURL) — join public UI origin and callback path into a registered `redirect_uri`.
//   - [`WithInteractive`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#WithInteractive) — mark a context so consumers may open a browser or block on the OAuth redirect.
//   - [`SavingTokenSource`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#SavingTokenSource) — wrap an [`oauth2.TokenSource`](https://pkg.go.dev/golang.org/x/oauth2#TokenSource) and run a hook after each successful token fetch (e.g. persist refresh).
//
// ### go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra
//
//   - [`ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra#ResolveOAuthContext) — RFC discovery via [`DiscoverOAuthRFC`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#DiscoverOAuthRFC), then MCP fallbacks when PRM or authorization-server metadata is absent: treat the **origin** of the normalized resource URL as the issuer, and assume `{issuer}/authorize`, `{issuer}/token`, `{issuer}/register`.
//
// ### go.rtnl.ai/endeavor/pkg/oauth/client/authcode
//
//   - [`Perform`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/authcode#Perform) — authorization code grant with PKCE, optional `resource` parameter, and caller-supplied `FetchCode`.
//   - [`ClientOAuth2Config`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/authcode#ClientOAuth2Config) — build [`oauth2.Config`](https://pkg.go.dev/golang.org/x/oauth2#Config) consistent with `Perform` for refresh and transports.
//
// ### go.rtnl.ai/endeavor/pkg/oauth/client/wait
//
//   - [`Registry`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/wait#Registry) — register by OAuth `state`, complete from the HTTP callback, unblock the goroutine waiting in `FetchCode`.
//
// ### go.rtnl.ai/endeavor/pkg/oauth/client/callbacks
//
//   - [`RedirectHandler`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/callbacks#RedirectHandler) — Gin handler that parses the redirect query, runs app `Deliver`/`RedirectURL`, and avoids leaking raw IdP errors to the browser.
//
// See the [README](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client?tab=readme) for more.
package client

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/oauth/client/internal/httpx"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"

	"go.rtnl.ai/x/rlog"
)

var discoveryTracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/oauth/client")

// -----------------------------------------------------------------------------
// Discovery — exported API (RFC 9728 / 8414)
// -----------------------------------------------------------------------------

// OAuthContext is the result of metadata discovery for an OAuth service.
type OAuthContext struct {
	// ServiceKey identifies this resource + issuer pair for registration lookup and persistence.
	ServiceKey ServiceKey
	// AuthServer is authorization server metadata (endpoints, supported methods) from RFC 8414 or equivalent.
	AuthServer AuthServerMetadata
}

// ResolveOAuthContext discovers protected resource metadata for appURL (RFC 9728),
// selects the first authorization server, fetches authorization server metadata (RFC 8414),
// and returns a normalized [ServiceKey] and [AuthServerMetadata]. MCP-only fallbacks are not applied;
// use package mcpextra for that.
func ResolveOAuthContext(ctx context.Context, appURL string, httpClient *http.Client) (OAuthContext, error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, discoveryTracer, "oclient.client.resolve_context")
	var err error
	defer func() { spanEnd("oauth resolve context finished", err) }()

	norm, _, asm, err := DiscoverOAuthRFC(ctx, appURL, httpClient)
	if err != nil {
		switch {
		case norm == "":
			teltrace.AddSpanEvent(ctx, "oclient.discovery.normalize_app_failed")
		case errors.Is(err, ErrProtectedResourceMetadataUnavailable):
			teltrace.AddSpanEvent(ctx, "oclient.discovery.prm_failed")
		case errors.Is(err, ErrAuthorizationServerMetadataUnavailable):
			teltrace.AddSpanEvent(ctx, "oclient.discovery.as_metadata_failed")
		case errors.Is(err, ErrNoAuthorizationServers):
			teltrace.AddSpanEvent(ctx, "oclient.discovery.no_authorization_servers")
		}
		return OAuthContext{}, err
	}

	octx, err := ComposeOAuthContext(ctx, norm, asm)
	if err != nil {
		if errors.Is(err, ErrAuthServerMetadataMissingIssuer) {
			teltrace.AddSpanEvent(ctx, "oclient.discovery.as_missing_issuer")
		}
		return OAuthContext{}, err
	}
	return octx, nil
}

// DiscoverOAuthRFC runs strict RFC discovery in order:
//  1. Normalize appURL to normApp.
//  2. Fetch PRM (RFC 9728) for normApp.
//  3. Take the first authorization_servers entry as issuer, fetch ASM (RFC 8414 / OpenID discovery).
func DiscoverOAuthRFC(ctx context.Context, appURL string, httpClient *http.Client) (normApp string, prm *ProtectedResourceMetadata, asm AuthServerMetadata, err error) {
	normApp, err = normalizeURL(appURL)
	if err != nil {
		return "", nil, AuthServerMetadata{}, errors.Join(ErrResolveOAuthContext, err)
	}

	prm, err = discoverProtectedResourceMetadata(ctx, normApp, httpClient)
	if err != nil {
		return normApp, nil, AuthServerMetadata{}, err
	}

	if len(prm.AuthorizationServers) == 0 {
		return normApp, prm, AuthServerMetadata{}, ErrNoAuthorizationServers
	}
	issuerRaw := strings.TrimSpace(prm.AuthorizationServers[0])
	if issuerRaw == "" {
		return normApp, prm, AuthServerMetadata{}, ErrNoAuthorizationServers
	}

	asm, err = FetchAuthorizationServerMetadata(ctx, issuerRaw, httpClient)
	if err != nil {
		return normApp, prm, AuthServerMetadata{}, err
	}
	return normApp, prm, asm, nil
}

// ComposeOAuthContext builds an [OAuthContext] from the normalized protected-resource URL and
// authorization-server metadata (issuer normalized into [ServiceKey]).
func ComposeOAuthContext(ctx context.Context, normAppURL string, asm AuthServerMetadata) (OAuthContext, error) {
	if strings.TrimSpace(asm.Issuer) == "" {
		return OAuthContext{}, ErrAuthServerMetadataMissingIssuer
	}

	normIssuer, err := normalizeURL(asm.Issuer)
	if err != nil {
		return OAuthContext{}, errors.Join(ErrNormalizeIssuerURL, err)
	}

	key := ServiceKey{IssuerURL: normIssuer, AppURL: normAppURL}
	rlog.DebugAttrs(ctx, "oauth discovery completed",
		slog.String("app_url", normAppURL),
		slog.String("issuer_url", normIssuer),
		slog.String("registration_endpoint", asm.RegistrationEndpoint),
	)

	return OAuthContext{ServiceKey: key, AuthServer: asm}, nil
}

// FetchAuthorizationServerMetadata fetches authorization server metadata for issuerURL (RFC 8414
// and OpenID Provider Configuration). It returns [ErrAuthorizationServerMetadataUnavailable]
// (joined with [ErrResolveOAuthContext]) when no document is found.
func FetchAuthorizationServerMetadata(ctx context.Context, issuerURL string, c *http.Client) (AuthServerMetadata, error) {
	for _, metaURL := range authorizationServerMetadataURLs(issuerURL) {
		if !httpx.AllowedMetadataURL(metaURL) {
			continue
		}
		asm, status, err := httpx.Get[AuthServerMetadata](ctx, c, metaURL, ErrHTTPResponseBodyTooLarge, ErrUnexpectedHTTPResponseStatus)
		if err != nil {
			rlog.DebugAttrs(ctx, "oauth as metadata fetch failed",
				slog.String("url", metaURL),
				slog.Int("status", status),
				slog.Any("err", err),
			)
			continue
		}
		return *asm, nil
	}

	return AuthServerMetadata{}, errors.Join(ErrResolveOAuthContext, ErrAuthorizationServerMetadataUnavailable)
}

// -----------------------------------------------------------------------------
// Discovery — internal (well-known URL construction + PRM fetch)
// -----------------------------------------------------------------------------

// prmURL is a PRM URL and resource URLpair for RFC 9728.
type prmURL struct {
	URL      string // RFC 9728 PRM URL (e.g. "/.well-known/oauth-protected-resource/mcp")
	Resource string // Resource URL (e.g. "https://mcp.example/mcp")
}

// protectedResourceMetadataURLs returns the RFC 9728 "at the resource" and "at the root" variants.
func protectedResourceMetadataURLs(resourceURL string) []prmURL {
	var urls []prmURL
	ru, err := url.Parse(resourceURL)
	if err != nil {
		return urls
	}

	// "At the resource" variant per RFC 9728 (e.g. "/.well-known/oauth-protected-resource/mcp").
	mu := *ru
	mu.Path = "/.well-known/oauth-protected-resource/" + strings.TrimLeft(ru.Path, "/")
	urls = append(urls, prmURL{URL: mu.String(), Resource: resourceURL})

	// "At the root" variant per RFC 9728 (e.g. "/.well-known/oauth-protected-resource").
	muRoot := *ru
	muRoot.Path = "/.well-known/oauth-protected-resource"
	origin := *ru
	origin.Path, origin.RawQuery, origin.Fragment = "", "", ""
	rootResource := strings.TrimSuffix(origin.String(), "/")
	urls = append(urls, prmURL{URL: muRoot.String(), Resource: rootResource})
	return urls
}

// authorizationServerMetadataURLs returns the RFC 8414 "at the root" and "at the issuer" variants.
func authorizationServerMetadataURLs(issuerURL string) []string {
	var urls []string
	baseURL, err := url.Parse(issuerURL)
	if err != nil {
		return nil
	}
	if baseURL.Path == "" || baseURL.Path == "/" {
		baseURL.Path = "/.well-known/oauth-authorization-server"
		urls = append(urls, baseURL.String())
		baseURL.Path = "/.well-known/openid-configuration"
		urls = append(urls, baseURL.String())
		return urls
	}
	originalPath := baseURL.Path
	baseURL.Path = "/.well-known/oauth-authorization-server/" + strings.TrimLeft(originalPath, "/")
	urls = append(urls, baseURL.String())
	baseURL.Path = "/.well-known/openid-configuration/" + strings.TrimLeft(originalPath, "/")
	urls = append(urls, baseURL.String())
	baseURL.Path = "/" + strings.Trim(originalPath, "/") + "/.well-known/openid-configuration"
	urls = append(urls, baseURL.String())
	return urls
}

// discoverProtectedResourceMetadata fetches RFC 9728 protected-resource metadata for resourceURL.
func discoverProtectedResourceMetadata(ctx context.Context, resourceURL string, c *http.Client) (*ProtectedResourceMetadata, error) {
	for _, candidate := range protectedResourceMetadataURLs(resourceURL) {
		if !httpx.AllowedMetadataURL(candidate.URL) {
			continue
		}

		prm, status, err := httpx.Get[ProtectedResourceMetadata](ctx, c, candidate.URL, ErrHTTPResponseBodyTooLarge, ErrUnexpectedHTTPResponseStatus)
		if err != nil {
			rlog.DebugAttrs(ctx, "oauth prm fetch failed",
				slog.String("url", candidate.URL),
				slog.Int("status", status),
				slog.Any("err", err),
			)
			continue
		}

		if prm.Resource != candidate.Resource {
			rlog.DebugAttrs(ctx, "oauth prm resource mismatch",
				slog.String("url", candidate.URL),
				slog.String("got", prm.Resource),
				slog.String("want", candidate.Resource),
			)
			continue
		}

		if len(prm.AuthorizationServers) == 0 {
			return nil, ErrNoAuthorizationServers
		}

		return prm, nil
	}

	return nil, errors.Join(ErrResolveOAuthContext, ErrProtectedResourceMetadataUnavailable)
}
