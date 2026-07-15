//go:build legacy_v1

// FIXME: (v2-store) media/serve is disabled in default builds until fully migrated.

package mediaserve

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
)

//===========================================================================
// Public
//===========================================================================

// ClientSnapshot collects request metadata for traces and security logs. The raw
// token is never stored in full; only a short fingerprint is derived for correlation.
func ClientSnapshot(c *gin.Context, rawToken string) (traceAttrs []attribute.KeyValue, infoAttrs []slog.Attr, debugAttrs []slog.Attr) {
	if c == nil || c.Request == nil {
		return nil, nil, nil
	}

	req := c.Request
	fp := tokenFingerprint(rawToken)

	// OpenTelemetry attributes: method + token fingerprint on every traced redeem.
	traceAttrs = append(traceAttrs,
		attrs.String("mediaserve.token_fp", fp),
		semconv.HTTPRequestMethodOriginal(req.Method),
	)

	// Optional request fields: user agent and client IP on trace; verbose copies on debug logs.
	if ua := req.UserAgent(); ua != "" {
		traceAttrs = append(traceAttrs, semconv.UserAgentOriginal(ua))
		debugAttrs = append(debugAttrs, slog.String("user_agent", ua))
	}

	clientIP := clientIPString(req)
	if clientIP != "" {
		traceAttrs = append(traceAttrs, attrs.String("mediaserve.client_ip", clientIP))
		debugAttrs = append(debugAttrs, slog.String("client_ip", clientIP))
	}

	if ref := req.Referer(); ref != "" {
		if len(ref) > maxRefererLogged {
			ref = ref[:maxRefererLogged] + "…"
		}
		traceAttrs = append(traceAttrs, attrs.String("mediaserve.referer", ref))
		debugAttrs = append(debugAttrs, slog.String("referer", ref))
	}

	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		debugAttrs = append(debugAttrs, slog.String("x_forwarded_for", xff))
	}
	if rip := req.Header.Get("X-Real-IP"); rip != "" {
		debugAttrs = append(debugAttrs, slog.String("x_real_ip", rip))
	}
	if cf := req.Header.Get("CF-Connecting-IP"); cf != "" {
		debugAttrs = append(debugAttrs, slog.String("cf_connecting_ip", cf))
	}

	// Info-level slog attrs: compact set suitable for default log sampling.
	infoAttrs = []slog.Attr{
		slog.String("event", "mediaserve.client_fetch"),
		slog.String("token_fp", fp),
		slog.String("client_ip", clientIP),
		slog.String("http_method", req.Method),
	}

	return traceAttrs, infoAttrs, debugAttrs
}

//===========================================================================
// Internal
//===========================================================================

// maxRefererLogged caps referer length in debug logs so a hostile client cannot flood log volume.
const maxRefererLogged = 512

// tokenFingerprint returns a short stable hash of the raw token for correlation without storing the secret.
func tokenFingerprint(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	h := hex.EncodeToString(sum[:])
	if len(h) > 16 {
		return h[:16]
	}
	return h
}

// clientIPString picks the best-effort client address from common proxy headers or RemoteAddr.
func clientIPString(req *http.Request) string {
	if req == nil {
		return ""
	}
	// Prefer CDN/proxy headers in common precedence order, then fall back to RemoteAddr.
	if cf := req.Header.Get("CF-Connecting-IP"); cf != "" {
		return strings.TrimSpace(cf)
	}
	if xri := req.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(req.RemoteAddr)
	}
	return host
}
