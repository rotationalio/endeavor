package mcp

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	gimletauth "go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/quarterdeck"
)

//                             ____
//                 ___________//__\\__________
//                /___________________________\
//                I___I___I___I___I___I___I___I
//                      < ,wWWWWwwWWWWw, >
//                     <  WW( 0 )( 0 )WW  >
//                    <      '-'  '-'      >
//                   <    ,._.--""--._.,    >
//                   <   ' \   .--.   / `   >
//                    <     './__\_\.'     >
//                  ___<.-.____________.-.>___
//                 (___/   \__________/   \___)
//                  |  \,_,/          \,_,/  |
//                .-|/^\ /^\ /^\ /^\ /^\ /^\ |-.
//               / (|/\| | | | | | | | | | /\|) \
//               '.___/| | | | | | | | | | \___.'
//                  || | | | | | | | | | | | |
//                  || | | | | | | | | | | | |
//                  || | | | | | | | | | | | |
//                  || | | | | | | | | | | | |
//                  || | | | | | | | | | | | |
//                  || | | | | | | | | | | | |
//                  || | | | | | | | | | | | |
//                  || | | | | | | | | | | | |
//                  || | | | | | | | | | | | |
//              jgs |\_/ \_/ \_/ \_/ \_/ \_/ |
//                  |                        |
//                  `""""""""""""""""""""""""`
//
// "I love trash! Toss this whole thing when OIDC/OAuth is ready."

// The access token cache TTL will be this amount of time before the token's
// expiration.
var oscarPreExpirationTTL = 30 * time.Second

// The request TTL for token discovery and exchange.
var oscarRequestTTL = 8 * time.Second

type tokenCache struct {
	sync.RWMutex
	tokens  map[[sha256.Size]byte]string
	expires map[[sha256.Size]byte]time.Time
}

const basicAuthHeaderPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Endeavor MCP authorization header</title>
</head>
<body>
<main>
<h1>Endeavor MCP authorization header</h1>
<p>Enter the client ID and client secret from Quarterdeck. This page creates the standard Basic authorization value in your browser; it does not send or save your credentials.</p>
<div id="credentials">
<p><label for="client-id">Client ID</label><br><input id="client-id" autocomplete="off" required></p>
<p><label for="client-secret">Client secret</label><br><input id="client-secret" type="password" autocomplete="off" required></p>
<button id="generate" type="button">Generate header</button>
</div>
<p><label for="authorization">Authorization header value</label><br><textarea id="authorization" rows="3" cols="64" readonly></textarea></p>
<button id="copy" type="button" disabled>Copy value</button>
<p id="status" role="status">Treat the generated value like a password.</p>
</main>
<script>
"use strict";
const clientID = document.getElementById("client-id");
const clientSecret = document.getElementById("client-secret");
const generate = document.getElementById("generate");
const output = document.getElementById("authorization");
const copy = document.getElementById("copy");
const status = document.getElementById("status");
generate.addEventListener("click", () => {
  if (!clientID.reportValidity() || !clientSecret.reportValidity()) return;
  const credentials = clientID.value + ":" + clientSecret.value;
  const bytes = new TextEncoder().encode(credentials);
  let binary = "";
  for (const byte of bytes) binary += String.fromCharCode(byte);
  output.value = "Basic " + btoa(binary);
  copy.disabled = false;
  status.textContent = "Header generated locally. Treat it like a password.";
});
copy.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(output.value);
    status.textContent = "Header copied. Treat it like a password.";
  } catch {
    output.select();
    status.textContent = "Could not copy automatically; select and copy the value.";
  }
});
</script>
</body>
</html>`

// Exchanges a Basic API key for a bearer token before continuing to the normal
// auth middleware. This is a temporary banana peel until OIDC/OAuth is fully
// supported for MCP API-key authentication.
func AcceptBasicAPIKeyMiddleware(auth *quarterdeck.Quarterdeck) (gin.HandlerFunc, error) {
	tokens := tokenCache{
		tokens:  make(map[[sha256.Size]byte]string),
		expires: make(map[[sha256.Size]byte]time.Time),
	}

	// Discover with a separate Quarterdeck client so this lookup does not mark
	// discovery as cached on the authenticator before its JWKS has been loaded.
	discoveryCtx, cancel := context.WithTimeout(context.Background(), oscarRequestTTL)
	defer cancel()

	appConfig, err := config.Get()
	if err != nil {
		return nil, fmt.Errorf("load Quarterdeck config for discovery: %w", err)
	}
	discoveryAuth, err := quarterdeck.New(
		appConfig.Auth.ConfigURL(), appConfig.Auth.Audience,
		quarterdeck.NoRun(), quarterdeck.NoSync(),
	)
	if err != nil {
		return nil, fmt.Errorf("create Quarterdeck discovery client: %w", err)
	}
	configuration, err := discoveryAuth.Config(discoveryCtx)
	if err != nil {
		return nil, fmt.Errorf("discover Quarterdeck authentication endpoint: %w", err)
	}
	if configuration == nil || configuration.Issuer == "" {
		return nil, errors.New("discover Quarterdeck authentication endpoint: missing issuer in OpenID configuration")
	}
	authenticateEndpoint := strings.TrimRight(configuration.Issuer, "/") + "/v1/authenticate"

	return func(c *gin.Context) {
		// Serve a browser-only credential helper at the MCP root when a browser
		// requests HTML; MCP clients continue through the normal auth flow.
		path := c.Request.URL.Path
		if c.Request.Method == http.MethodGet && (path == "/mcp" || path == "/mcp/") &&
			c.NegotiateFormat(binding.MIMEJSON, binding.MIMEHTML) == binding.MIMEHTML {
			c.Header("Cache-Control", "no-store")
			c.Header("Referrer-Policy", "no-referrer")
			c.Header("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(basicAuthHeaderPage))
			c.Abort()
			return
		}

		ctx, span, end := tracing.StartSpan(c.Request.Context(), tracer, "oscar.authenticate")
		c.Request = c.Request.WithContext(ctx)

		// Record every normal exit without exposing credentials, tokens, or
		// response bodies.
		reason := "auth_handler_rejected"
		entries := -1
		defer func() {
			// Count the cache size metric.
			tokens.RLock()
			entries = len(tokens.tokens)
			tokens.RUnlock()
			span.SetAttributes(attribute.Int("oscar.cache_entries", entries))

			if !c.IsAborted() {
				tracing.AddSpanEvent(ctx, "oscar.authentication.succeeded")
				end("authentication succeeded", nil)
			} else {
				tracing.AddSpanEvent(ctx, "oscar.authentication.failed", attribute.String("reason", reason))
				end("", errors.New(reason))
			}
		}()

		// If there is a Basic auth header use it to exchange for a bearer
		// token, otherwise fall back to the normal auth handler.
		clientID, clientSecret, ok := c.Request.BasicAuth()
		if !ok {
			c.Next()
			return
		}

		// Determine if we have an unexpired access token in the cache.
		key := sha256.Sum256([]byte(c.GetHeader("Authorization")))
		accessToken := ""
		tokens.RLock()
		if accessToken = tokens.tokens[key]; !tokens.expires[key].After(time.Now()) {
			accessToken = ""
		}
		tokens.RUnlock()
		span.SetAttributes(attribute.Bool("oscar.cache_hit", accessToken != ""))

		if accessToken == "" {
			// Bound the token exchange without locking the cache so other requests
			// can continue using cached tokens.
			exchangeCtx, cancel := context.WithTimeout(ctx, oscarRequestTTL)
			defer cancel()

			requestBody := struct {
				ClientID     string `json:"client_id"`
				ClientSecret string `json:"client_secret"`
			}{ClientID: clientID, ClientSecret: clientSecret}

			request, err := auth.NewRequest(exchangeCtx, http.MethodPost, authenticateEndpoint, requestBody)
			if err != nil {
				reason = "request_construction_failed"
				if exchangeCtx.Err() != nil {
					reason = "request_construction_canceled_or_timed_out"
				}
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}

			var reply struct {
				AccessToken string `json:"access_token"`
				// Omit expires_in; we'll use the token's actual expiration time.
			}
			_, err = auth.Do(request, &reply)
			if err != nil || reply.AccessToken == "" {
				reason = "exchange_failed"
				if exchangeCtx.Err() != nil {
					reason = "exchange_canceled_or_timed_out"
				}
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}
			cancel() // Exchange complete.

			// Parse only for cache expiry; the auth handler still validates the
			// token. ParseUnverified also lets us reject a missing exp instead
			// of panicking in ExpiresAt.
			accessToken = reply.AccessToken
			claims, err := gimletauth.ParseUnverified(accessToken)
			if err != nil || claims.ExpiresAt == nil {
				reason = "token_expiration_invalid"
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}
			expiresAt := claims.ExpiresAt.Time.Add(-oscarPreExpirationTTL)

			// Cache the token and sweep expired entries whenever we take a
			// write lock. Concurrent exchanges may produce different valid
			// tokens; the last token write wins.
			tokens.Lock()
			now := time.Now()
			for cachedKey, expiration := range tokens.expires {
				if !expiration.After(now) {
					delete(tokens.tokens, cachedKey)
					delete(tokens.expires, cachedKey)
				}
			}
			if expiresAt.After(now) {
				tokens.tokens[key] = accessToken
				tokens.expires[key] = expiresAt
			}
			tokens.Unlock()
		}

		c.Request.Header.Set("Authorization", "Bearer "+accessToken)
		c.Next()
	}, nil
}
