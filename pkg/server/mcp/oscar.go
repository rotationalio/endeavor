package mcp

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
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
	tokens  map[string]string
	expires map[string]time.Time
}

// Exchanges a Basic API key for a bearer token before running the normal auth
// middleware. This is a temporary banana peel until OIDC/OAuth is fully
// supported for MCP API-key authentication.
func AcceptBasicAPIKeyMiddleware(auth *quarterdeck.Quarterdeck, authHandler gin.HandlerFunc) gin.HandlerFunc {
	tokens := tokenCache{
		tokens:  make(map[string]string),
		expires: make(map[string]time.Time),
	}

	return func(c *gin.Context) {
		ctx, span, end := tracing.StartSpan(c.Request.Context(), tracer, "oscar.authenticate")
		c.Request = c.Request.WithContext(ctx)

		// Record every normal exit without exposing credentials, tokens, or
		// response bodies.
		success := false
		reason := "auth_handler_rejected"
		entries := -1
		defer func() {
			span.SetAttributes(attribute.Int("oscar.cache_entries", entries))
			if success {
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
			authHandler(c)
			if !c.IsAborted() {
				success = true
				c.Next()
			}
			return
		}

		// Determine if we have an unexpired access token in the cache.
		hash := sha256.Sum256([]byte(c.GetHeader("Authorization")))
		key := string(hash[:])
		accessToken := ""
		tokens.RLock()
		if accessToken = tokens.tokens[key]; !tokens.expires[key].After(time.Now()) {
			accessToken = ""
		}
		tokens.RUnlock()
		span.SetAttributes(attribute.Bool("oscar.cache_hit", accessToken != ""))

		if accessToken == "" {
			// Bound discovery and exchange together without lock to prevent
			// blocking other requests that use the cache.
			exchangeCtx, cancel := context.WithTimeout(ctx, oscarRequestTTL)
			defer cancel()

			configuration, err := auth.Config(exchangeCtx)
			if err != nil || configuration == nil || configuration.Issuer == "" {
				reason = "discovery_failed"
				if exchangeCtx.Err() != nil {
					reason = "discovery_canceled_or_timed_out"
				}
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}

			endpoint := strings.TrimRight(configuration.Issuer, "/") + "/v1/authenticate"
			requestBody := struct {
				ClientID     string `json:"client_id"`
				ClientSecret string `json:"client_secret"`
			}{ClientID: clientID, ClientSecret: clientSecret}

			request, err := auth.NewRequest(exchangeCtx, http.MethodPost, endpoint, requestBody)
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
			entries = len(tokens.tokens) // Count the cache size metric.
			tokens.Unlock()
		}

		c.Request.Header.Set("Authorization", "Bearer "+accessToken)
		authHandler(c)
		if !c.IsAborted() {
			success = true
			c.Next()
		}
	}
}
