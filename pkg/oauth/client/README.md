# `pkg/oauth/client`

OAuth 2.0 **client**: RFC 9728 + 8414 discovery, RFC 7591 DCR, auth code + PKCE + optional `resource` (`authcode` subpackage), in-process `state` wait (`wait`), optional Gin callback (`callbacks`). Callers own HTTP routes and product-specific wiring.

## Features

Exported APIs by import path:

### `go.rtnl.ai/endeavor/pkg/oauth/client`

- [`ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ResolveOAuthContext) — RFC 9728 + RFC 8414 discovery only (strict; no MCP fallbacks).
- [`DiscoverOAuthRFC`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#DiscoverOAuthRFC) / [`FetchAuthorizationServerMetadata`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#FetchAuthorizationServerMetadata) / [`ComposeOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ComposeOAuthContext) — staged RFC discovery and composition (for custom callers and for `mcpextra`).
- [`RegisterWithDCR`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#RegisterWithDCR) — single dynamic client registration POST (RFC 7591).
- [`RegistrationStore`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#RegistrationStore) — in-memory `client_id` lookup per [`ServiceKey`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ServiceKey), with optional DCR on first use.
- [`RedirectURL`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#RedirectURL) — join public UI origin and callback path into a registered `redirect_uri`.
- [`WithInteractive`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#WithInteractive) — mark a context so consumers may open a browser or block on the OAuth redirect.
- [`SavingTokenSource`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#SavingTokenSource) — wrap an [`oauth2.TokenSource`](https://pkg.go.dev/golang.org/x/oauth2#TokenSource) and run a hook after each successful token fetch (e.g. persist refresh).

### `go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra`

- [`ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra#ResolveOAuthContext) — RFC discovery via [`DiscoverOAuthRFC`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#DiscoverOAuthRFC), then MCP fallbacks when PRM or authorization-server metadata is absent: treat the **origin** of the normalized resource URL as the issuer, and assume `{issuer}/authorize`, `{issuer}/token`, `{issuer}/register`.

### `go.rtnl.ai/endeavor/pkg/oauth/client/authcode`

- [`Perform`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/authcode#Perform) — authorization code grant with PKCE, optional `resource` parameter, and caller-supplied `FetchCode`.
- [`ClientOAuth2Config`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/authcode#ClientOAuth2Config) — build [`oauth2.Config`](https://pkg.go.dev/golang.org/x/oauth2#Config) consistent with `Perform` for refresh and transports.

### `go.rtnl.ai/endeavor/pkg/oauth/client/wait`

- [`Registry`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/wait#Registry) — register by OAuth `state`, complete from the HTTP callback, unblock the goroutine waiting in `FetchCode`.

### `go.rtnl.ai/endeavor/pkg/oauth/client/callbacks`

- [`RedirectHandler`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/callbacks#RedirectHandler) — Gin handler that parses the redirect query, runs app `Deliver`/`RedirectURL`, and avoids leaking raw IdP errors to the browser.

## Example: Discovery + redirect URI + DCR (store)

Use [`ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ResolveOAuthContext) when the IdP publishes well-known metadata (RFC 9728 + 8414). For MCP HTTP URLs that often omit those documents, see [Example: MCP discovery with mcpextra](#example-mcp-discovery-with-mcpextra) at the end of this README.

```go
// Fetch PRM for resourceURL, pick an authorization server, load AS metadata (RFC 9728 + 8414 only).
octx, err := oauthclient.ResolveOAuthContext(ctx, resourceURL, httpClient)
// octx.ServiceKey — stable id for this resource + issuer; octx.AuthServer — endpoints + registration_endpoint.

// Build the exact redirect_uri registered at the IdP (origin is your public UI base; path must start with "/").
redirectURI, err := oauthclient.RedirectURL(origin, "/oauth/callback")

// In-memory store: return existing client_id for this ServiceKey, or POST to registration_endpoint (DCR) once.
store := oauthclient.NewRegistrationStore()
app, err := store.GetOrCreate(ctx, octx.ServiceKey, httpClient,
    octx.AuthServer.RegistrationEndpoint,
    oauthclient.RegistrationOptions{ClientName: "my-app", RedirectURI: redirectURI},
)
```

## Example: DCR without the store

```go
// Single RFC 7591 registration POST when you manage storage yourself (no RegistrationStore).
app, err := oauthclient.RegisterWithDCR(ctx, httpClient, registrationEndpoint, oauthclient.DCRRequest{
    RedirectURIs:  []string{redirectURI}, // required — must include the redirect you use in the code flow
    ClientName:    "my-app",
    GrantTypes:    []string{"authorization_code"},
    ResponseTypes: []string{"code"},
})
```

## Example: `wait.Registry` + `authcode.Perform`

[`ParseStateFromAuthorizeURL`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ParseStateFromAuthorizeURL) must match the `state` your HTTP callback passes to [`Registry.Complete`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/wait#Registry.Complete).

```go
// Maps OAuth "state" → channel so the HTTP callback can unblock this goroutine (TTL: 0 uses wait.DefaultTTL).
reg := wait.NewRegistry[string](0)

// PKCE + authorize URL + token exchange; blocks inside FetchCode until redirect or cancel.
res, err := authcode.Perform(authcode.PerformParams{
    Ctx:         ctx,
    HTTPClient:  httpClient,            // used for POST to token endpoint
    AuthServer:  octx.AuthServer,       // authorize + token URLs from discovery
    App:         app,                   // client_id / secret from DCR or manual Put
    RedirectURL: redirectURI,           // must match registered redirect_uri
    ResourceURL: resourceURL,           // optional: sent as resource on authorize + token (RFC 8707-style)
    FetchCode: func(ctx context.Context, authorizeURL string) (code, state string, err error) {
        // Same state string the browser will send back; must match Registry.Complete’s first argument.
        st, perr := oauthclient.ParseStateFromAuthorizeURL(authorizeURL)
        if perr != nil {
            return "", "", perr
        }
        ch := reg.Register(st, "opaque-session") // optional metadata for your app; not sent to IdP
        defer reg.Cancel(st)                       // drop wait entry if this goroutine gives up early
        // Open authorizeURL in the user’s browser; user signs in and IdP redirects to your callback.
        select {
        case r := <-ch:
            if r.Err != nil {
                return "", "", r.Err // IdP error, timeout, state mismatch, etc.
            }
            return r.Code.Code, r.Code.State, nil // code + state for Perform to verify and exchange
        case <-ctx.Done():
            return "", "", ctx.Err()
        }
    },
})
// res.Token — new access (and refresh if AS issued one); res.Config — same oauth2.Config for later refresh.
```

## Example: Gin callback → `Complete`

```go
// Gin route for the registered redirect_uri: parses query, notifies waiters, then redirects the browser.
// Add: import "log/slog" when using QueueSideEffects below.
r.GET("/oauth/callback", callbacks.RedirectHandler(callbacks.RedirectHandlerOptions{
    Deliver: func(c *gin.Context, state, code, stateQuery, oauthErr string) (callbacks.ContextKey, bool, error) {
        // Complete finds the pending Register(state) and sends code/err to FetchCode’s channel.
        _, ok, err := reg.Complete(state, code, stateQuery, oauthErr)
        if err != nil {
            // Unknown/expired state → handler responds 400 with a generic body (no raw IdP text).
            return "", false, err // e.g. errors.Is(err, oauthclient.ErrOAuthUnknownOrExpiredState)
        }
        if !ok {
            // IdP returned ?error=… or missing code; waiter got Err already — tell handler “incomplete”.
            return "", false, nil
        }
        // Success: opaque key for your app (e.g. session id); handler then calls QueueSideEffects and RedirectURL.
        return "ctx-key", true, nil
    },
    // Runs only after Deliver returns success; log failures here — RedirectHandler still redirects (303).
    QueueSideEffects: func(c *gin.Context, k callbacks.ContextKey) {
        slog.InfoContext(c.Request.Context(), "oauth redirect completed",
            "context_key", string(k))
        // e.g. notify SSE subscribers, enqueue “finish connect”, write audit — avoid blocking the response.
    },
    RedirectURL: func(k callbacks.ContextKey) string { return "/done?k=" + string(k) }, // 303 Location
}))
```

## Example: Refresh + persist tokens

```go
// Refresh when access expires: base source exchanges refresh_token; ReuseTokenSource caches the latest token.
src := oauth2.ReuseTokenSource(tok, res.Config.TokenSource(ctx, tok))
// Wrap so every successful refresh is persisted (library does not write to disk or DB).
client := oauth2.NewClient(ctx, oauthclient.SavingTokenSource{
    Inner: src,
    OnToken: func(t *oauth2.Token) { /* save AccessToken, RefreshToken, Expiry */ },
})
```

## Example: MCP discovery with mcpextra

The root [`client`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client) package is **RFC-only**: if well-known metadata is missing, [`ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ResolveOAuthContext) returns an error (e.g. [`ErrProtectedResourceMetadataUnavailable`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ErrProtectedResourceMetadataUnavailable)).

For **MCP HTTP endpoints** that omit metadata documents, import [`mcpextra`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra): [`mcpextra.ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra#ResolveOAuthContext) runs the same RFC path first, then applies **MCP-oriented fallbacks** (resource URL origin as authorization server; synthetic `/authorize`, `/token`, `/register` under that origin—compatible with older MCP servers and the go-sdk `AuthorizationCodeHandler` shape). The Endeavor MCP gateway uses this for integration connect.

```go
import oauthmcpextra "go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra"

octx, err := oauthmcpextra.ResolveOAuthContext(ctx, mcpEndpointURL, httpClient)
// Same oauth.OAuthContext as ResolveOAuthContext; falls back when PRM or AS metadata is absent.
// Continue with RedirectURL, RegistrationStore, authcode.Perform, etc., as in the discovery section above.
```

## Notes

- **Interactive** — Integrations that block on the browser callback should return [`ErrOAuthInteractiveRequired`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ErrOAuthInteractiveRequired) from `FetchCode` when the context was not marked with [`WithInteractive`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#WithInteractive), so background work never hangs waiting for a redirect.
- **Discovery HTTP** — metadata fetches use an allowlist (HTTPS, or local HTTP for dev). PRM documents whose `resource` does not match the URL under discovery are skipped.
- **Persistence** — registrations and tokens are not stored by these packages; use your DB + [`RegistrationStore.Put`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#RegistrationStore.Put) / [`SavingTokenSource`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#SavingTokenSource) as needed.
- **Errors** — classify with [`errors.Is`](https://pkg.go.dev/errors#Is) / [`errors.As`](https://pkg.go.dev/errors#As). Root `client` re-exports several `wait` errors as `ErrOAuth…` (e.g. [`ErrOAuthUnknownOrExpiredState`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ErrOAuthUnknownOrExpiredState)). Importing applications usually expose their own error types and do not re-export these sentinels.

## Testing

```bash
# Unit and integration tests for all core client and MCP extras.
go test ./pkg/oauth/client/... ./pkg/oauth/client/mcpextra/...

# Run tests with the race detector enabled (recommended for CI):
go test -race ./pkg/oauth/client/... ./pkg/oauth/client/mcpextra/...
```

## Spec / coverage gaps

- **PRM & AS metadata (RFC 9728 / 8414)** — Only a small set of JSON fields is decoded; everything else is ignored (e.g. JWKS, introspection/revocation/PAR, `mTLS` endpoints).
- **Multiple authorization servers** — Uses the **first** `authorization_servers` entry from PRM; no selection or fallback among the rest.
- **Issuer / document trust** — No cryptographic checks on issuer identity; AS metadata is the first successful well-known response (with PRM `resource` matching for PRM docs only).
- **Metadata URL reachability** — Fetches are restricted to HTTPS or HTTP on loopback/localhost; other HTTP metadata URLs are skipped.
- **Authorization code + PKCE** — PKCE is **S256** only; [`authcode.Perform`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/authcode#Perform) does not populate `Scopes` on [`oauth2.Config`](https://pkg.go.dev/golang.org/x/oauth2#Config) (supply scopes yourself if you extend the config or flow).
- **DCR (RFC 7591)** — Narrow request/response shape (client id/secret and a few fields); no registration management, `software_statement`, or full client metadata round-trip.
- **Token endpoint auth** — Explicit preference only for `client_secret_post` / `client_secret_basic` / `none` when listed in metadata; other `token_endpoint_auth_methods_supported` values are not first-class.
- **PRM / AS metadata missing** — [`ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client#ResolveOAuthContext) returns an error; [`mcpextra.ResolveOAuthContext`](https://pkg.go.dev/go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra#ResolveOAuthContext) adds MCP-oriented synthetic metadata for older servers (see [example](#example-mcp-discovery-with-mcpextra) below).
