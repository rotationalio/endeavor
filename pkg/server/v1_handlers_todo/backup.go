//go:build legacy_backup

// FIXME: (v2-store) retained legacy backup HTTP implementation; v2 route currently returns 503.

package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/x/rlog"
)

// DownloadBackup streams a database backup as application/octet-stream.
//
// The response body is written incrementally. If backup fails after some bytes have been sent,
// the client may hold a truncated ZIP; clients must discard the download on any error or
// non-2xx completion and must not treat partial bytes as a valid archive.
func (s *Server) DownloadBackup(c *gin.Context) {
	var (
		err       error
		started   = time.Now().UTC()
		userID    string
		validated = false
	)
	ctx, _, spanEnd := teltrace.StartSpan(c.Request.Context(), tracer, "api.backup.download")
	defer func() { spanEnd("backup download finished", err) }()

	// Optional actor id for audit.
	// gimlet's SubjectID() indexes Subject[0]; empty JWT sub panics — skip when sub is absent.
	if claims, cerr := auth.GetClaims(c); cerr == nil && claims.Subject != "" {
		if _, id, e := claims.SubjectID(); e == nil {
			userID = id.String()
		}
	}

	// Rows-only by default; pass ?media=true to stream media/ blob payloads.
	includeMedia := strings.EqualFold(c.Query("media"), "true")

	// Streaming attachment headers (no Content-Length until the body completes).
	filename := fmt.Sprintf("endeavor-backup-%s.endb.zip", started.Format("20060102T150405Z"))
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filename))

	cw := &countingResponseWriter{ResponseWriter: c.Writer}

	// Same Backuper as the CLI; post-write validate is skipped for non-file writers.
	b := backup.Backuper{
		Store:         s.store,
		Blobs:         s.blobs,
		IncludeMedia:  includeMedia,
		SourceDSNHint: s.conf.DatabaseURL,
	}
	if _, err = b.Run(ctx, cw); err != nil {
		// Failure audit: include partial byte count from the wrapper.
		rlog.ErrorAttrs(ctx, "endb api backup",
			slog.String("user_id", userID),
			slog.String("action", "backup"),
			slog.Int64("file_size", cw.n),
			slog.Int("table_counts", len(models.Registry())),
			slog.Time("started", started),
			slog.Time("finished", time.Now().UTC()),
			slog.Bool(backup.AttrValidated, validated),
			slog.Any("error", err),
		)
		_ = c.Error(err)
		if !c.Writer.Written() {
			c.String(http.StatusInternalServerError, "backup failed")
		}
		return
	}

	// Success audit: streamed size is known from countingResponseWriter.
	rlog.InfoAttrs(ctx, "endb api backup",
		slog.String("user_id", userID),
		slog.String("action", "backup"),
		slog.Int64("file_size", cw.n),
		slog.Int("table_counts", len(models.Registry())),
		slog.Time("started", started),
		slog.Time("finished", time.Now().UTC()),
		slog.Bool(backup.AttrValidated, validated),
		slog.Bool(backup.AttrIncludeMedia, includeMedia),
	)
}

// countingResponseWriter wraps gin's writer to count response bytes for audit logs
// (streaming responses have no Content-Length until the body is finished).
type countingResponseWriter struct {
	gin.ResponseWriter
	n int64
}

// Write counts bytes written so audit logs can record streamed backup size after the response completes.
func (w *countingResponseWriter) Write(p []byte) (int, error) {
	n, err := w.ResponseWriter.Write(p)
	w.n += int64(n)
	return n, err
}

// WriteString is like [countingResponseWriter.Write] for string bodies without an extra allocation.
func (w *countingResponseWriter) WriteString(s string) (int, error) {
	n, err := w.ResponseWriter.WriteString(s)
	w.n += int64(n)
	return n, err
}

// Flush forwards to the underlying [http.Flusher] when present (Gin's response writer).
func (w *countingResponseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
