//go:build legacy_v1

// FIXME: (v2-store) media/serve is disabled in default builds until fully migrated.

package mediaserve

import (
	stderrors "errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

//===========================================================================
// HTTP handler
//===========================================================================

// Handler returns a Gin handler for GET /v1/media/secure/:filename. The process
// must call [Init] before any request reaches this handler. The :filename segment
// is only used to give the client a filename to save the file as and is ignored
// here.
func Handler(tr trace.Tracer) gin.HandlerFunc {
	return func(c *gin.Context) {
		var handlerErr error

		// Enforce GET-only
		if c.Request.Method != http.MethodGet {
			c.Status(http.StatusMethodNotAllowed)
			return
		}

		raw := c.Query("token")
		baseAttrs, infoAttrs, debugAttrs := ClientSnapshot(c, raw)

		// Child span for redeem; defer records handlerErr once the request exits.
		ctx, span, endSpan := teltrace.StartSpan(c.Request.Context(), tr, "mediaserve.redeem",
			trace.WithAttributes(baseAttrs...))
		defer func() { endSpan("mediaserve redeem finished", handlerErr) }()
		c.Request = c.Request.WithContext(ctx)

		// Always stamp result + HTTP status on the span (runs after body handlers return).
		outcome := "ok"
		httpStatus := http.StatusOK
		defer func() {
			span.SetAttributes(
				attrs.String("mediaserve.redeem.result", outcome),
				attribute.Int("http.status_code", httpStatus),
			)
		}()

		// Missing token: 404 + security logs, no Open().
		if raw == "" {
			outcome = "missing_token"
			httpStatus = http.StatusNotFound
			handlerErr = ErrLinkUnavailable
			c.Status(httpStatus)
			logClientFetch(c, infoAttrs, debugAttrs, outcome, httpStatus, nil, nil)
			return
		}

		// Redeem + load media + open blob stream (errors mapped to 404 vs 500).
		res, err := Open(ctx, raw)
		if err != nil {
			handlerErr = err
			if stderrors.Is(err, ErrLinkUnavailable) {
				outcome = redeemOutcome(err)
				httpStatus = http.StatusNotFound
			} else {
				outcome = "internal_error"
				httpStatus = http.StatusInternalServerError
			}
			c.Status(httpStatus)
			logClientFetch(c, infoAttrs, debugAttrs, outcome, httpStatus, nil, nil)
			return
		}
		defer res.ReadCloser.Close()

		// Annotate span with grant/media ids and fetch accounting (no raw token).
		if res.Redemption != nil {
			span.SetAttributes(
				attrs.ULID(resource.Grant, res.Redemption.GrantID),
				attrs.ULID(resource.Media, res.Redemption.ResourceID),
				attrs.String("mediaserve.grant.kind", res.Redemption.ResourceType.String()),
				attrs.Int("mediaserve.use_count", res.Redemption.UseCount),
				attrs.Int("mediaserve.max_uses", res.Redemption.MaxUses),
			)
		}

		// Response headers, then stream body; copy errors become span + log outcome.
		c.Header("Content-Type", res.ContentType)
		if disp := contentDispositionInline(res.FileName); disp != "" {
			c.Header("Content-Disposition", disp)
		}

		c.Status(http.StatusOK)
		httpStatus = http.StatusOK
		if _, err = io.Copy(c.Writer, res.ReadCloser); err != nil {
			handlerErr = err
			outcome = "stream_error"
			logClientFetch(c, infoAttrs, debugAttrs, outcome, http.StatusOK, res.Redemption, err)
			return
		}

		// Stream completed; log success with redemption snapshot.
		logClientFetch(c, infoAttrs, debugAttrs, outcome, httpStatus, res.Redemption, nil)
	}
}

//===========================================================================
// Handler helpers
//===========================================================================

// contentDispositionInline builds an inline Content-Disposition value when a filename is known.
// See RFC 2183: https://datatracker.ietf.org/doc/html/rfc2183
func contentDispositionInline(filename string) string {
	if filename == "" {
		return ""
	}
	return mime.FormatMediaType("inline", map[string]string{"filename": filename})
}

// redeemOutcome maps handler errors to a short span or log label for unavailable links.
func redeemOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if stderrors.Is(err, ErrLinkUnavailable) {
		return "unavailable"
	}
	return "error"
}

// logClientFetch writes Info and Debug security log lines for one mediaserve request.
func logClientFetch(c *gin.Context, infoAttrs, debugAttrs []slog.Attr, outcome string, status int, red *models.Redemption, streamErr error) {
	ctx := c.Request.Context()

	head := []slog.Attr{
		slog.String("outcome", outcome),
		slog.Int("http_status", status),
	}
	var tail []slog.Attr
	if red != nil {
		tail = append(tail,
			slog.String("grant_id", red.GrantID.String()),
			slog.String("grant_kind", red.ResourceType.String()),
			slog.String("resource_id", red.ResourceID.String()),
			slog.Int("use_count", red.UseCount),
			slog.Int("max_uses", red.MaxUses),
		)
	}
	if streamErr != nil {
		tail = append(tail, slog.Any("err", streamErr))
	}

	// Info: [ClientSnapshot] compact attrs; Debug: verbose headers — same outcome / redemption / stream tail.
	infoLine := append(append(append([]slog.Attr{}, head...), infoAttrs...), tail...)
	rlog.InfoAttrs(ctx, "mediaserve client fetch", infoLine...)

	debugLine := append(append(append([]slog.Attr{}, head...), debugAttrs...), tail...)
	rlog.DebugAttrs(ctx, "mediaserve client fetch (verbose)", debugLine...)
}
