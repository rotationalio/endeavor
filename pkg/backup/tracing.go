package backup

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// OpenTelemetry attribute keys and slog field names shared across backup, restore, and validate
// so operators can correlate logs and traces without parsing message text.
const (
	AttrTable         = "endb.table"
	AttrRows          = "endb.rows"
	AttrBytes         = "endb.bytes"
	AttrMode          = "endb.mode"
	AttrDryRun        = "endb.dry_run"
	AttrTargetVersion = "endb.target_version"
	AttrBackupVersion = "endb.backup_version"
	AttrModelVersion  = "endb.model_version"
	AttrSchemaVersion = "endb.schema_version"
	AttrIncludeMedia  = "endb.include_media"
	AttrValidated     = "endb.validated"
	AttrErrorName     = "endb.error_name"
)

// ContextWithoutBackupTracing returns a child of ctx where [Backuper.Run], [RestorerV2.Run],
// and [Validate] do not create OpenTelemetry spans inside pkg/backup. Structured logs
// ([rlog]) are unchanged. HTTP and other callers keep tracing by default.
func ContextWithoutBackupTracing(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKeyNoBackupTrace{}, true)
}

type ctxKeyNoBackupTrace struct{}

// backupTracingSuppressed is true when ctx was wrapped with [ContextWithoutBackupTracing].
func backupTracingSuppressed(ctx context.Context) bool {
	v, _ := ctx.Value(ctxKeyNoBackupTrace{}).(bool)
	return v
}

// maybeSpan starts a named span unless backup tracing is suppressed for ctx.
// When suppressed, the returned span is from [trace.SpanFromContext] (typically non-recording)
// so [trace.Span.SetAttributes] and related calls remain safe.
func maybeSpan(ctx context.Context, tr trace.Tracer, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span, teltrace.SpanEnd) {
	if backupTracingSuppressed(ctx) {
		return ctx, trace.SpanFromContext(ctx), func(string, error) {}
	}
	ctx, span, end := teltrace.StartSpan(ctx, tr, name, opts...)
	return ctx, span, end
}
