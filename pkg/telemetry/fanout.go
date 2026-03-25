package telemetry

import (
	"context"
	"errors"
	"log/slog"
)

// fanOutHandler forwards each record to two handlers. Enabled returns true if either
// child would accept the level so records are not dropped when sinks disagree on level.
type fanOutHandler struct {
	primary, secondary slog.Handler
}

// Enabled returns true if either child would accept the level so records are
// not dropped when sinks disagree on level.
func (f *fanOutHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return f.primary.Enabled(ctx, level) || f.secondary.Enabled(ctx, level)
}

// Handle forwards each record to both children.
func (f *fanOutHandler) Handle(ctx context.Context, r slog.Record) error {
	var err error
	if f.primary.Enabled(ctx, r.Level) {
		err = errors.Join(err, f.primary.Handle(ctx, r.Clone()))
	}
	if f.secondary.Enabled(ctx, r.Level) {
		err = errors.Join(err, f.secondary.Handle(ctx, r.Clone()))
	}
	return err
}

func (f *fanOutHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &fanOutHandler{
		primary:   f.primary.WithAttrs(attrs),
		secondary: f.secondary.WithAttrs(attrs),
	}
}

func (f *fanOutHandler) WithGroup(name string) slog.Handler {
	return &fanOutHandler{
		primary:   f.primary.WithGroup(name),
		secondary: f.secondary.WithGroup(name),
	}
}
