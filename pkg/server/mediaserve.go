package server

import (
	"context"
	stderrors "errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/x/rlog"
)

// ServeSecureMedia handles GET /v2/media/secure/:filename. The process must call
// [mediaserve.Init] before any request reaches this handler. The :filename segment
// is only used to give the client a filename to save the file as and is ignored here.
func ServeSecureMedia(ctx context.Context, c *gin.Context) *errors.HTTPError {
	// Enforce GET-only
	if c.Request.Method != http.MethodGet {
		c.Status(http.StatusMethodNotAllowed)
		return nil
	}

	raw := c.Query("token")
	baseAttrs, infoAttrs, debugAttrs := mediaserve.ClientSnapshot(c, raw)
	span := trace.SpanFromContext(ctx)
	if len(baseAttrs) > 0 {
		span.SetAttributes(baseAttrs...)
	}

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
		c.Status(httpStatus)
		logSecureMediaFetch(c, infoAttrs, debugAttrs, outcome, httpStatus, nil, nil)
		return nil
	}

	// Redeem + load media + open blob stream (errors mapped to 404 vs 500).
	res, err := mediaserve.Open(ctx, raw)
	if err != nil {
		if stderrors.Is(err, mediaserve.ErrLinkUnavailable) {
			outcome = redeemSecureMediaOutcome(err)
			httpStatus = http.StatusNotFound
		} else {
			outcome = "internal_error"
			httpStatus = http.StatusInternalServerError
		}
		c.Status(httpStatus)
		logSecureMediaFetch(c, infoAttrs, debugAttrs, outcome, httpStatus, nil, nil)
		return nil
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
		outcome = "stream_error"
		logSecureMediaFetch(c, infoAttrs, debugAttrs, outcome, http.StatusOK, res.Redemption, err)
		return nil
	}

	// Stream completed; log success with redemption snapshot.
	logSecureMediaFetch(c, infoAttrs, debugAttrs, outcome, httpStatus, res.Redemption, nil)
	return nil
}

// contentDispositionInline builds an inline Content-Disposition value when a filename is known.
// See RFC 2183: https://datatracker.ietf.org/doc/html/rfc2183
func contentDispositionInline(filename string) string {
	if filename == "" {
		return ""
	}
	return mime.FormatMediaType("inline", map[string]string{"filename": filename})
}

// redeemSecureMediaOutcome maps handler errors to a short span or log label for unavailable links.
func redeemSecureMediaOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if stderrors.Is(err, mediaserve.ErrLinkUnavailable) {
		return "unavailable"
	}
	return "error"
}

// logSecureMediaFetch writes Info and Debug security log lines for one mediaserve request.
func logSecureMediaFetch(c *gin.Context, infoAttrs, debugAttrs []slog.Attr, outcome string, status int, red *models.Redemption, streamErr error) {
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
