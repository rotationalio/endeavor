package tracing

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/x/rlog"
)

const maskedErrMaxBytes = 512

// RecordMaskedFailure records a span event and an error log when a detailed
// failure is withheld from API clients. If err is nil or eventName is empty,
// this function does nothing.
func RecordMaskedFailure(ctx context.Context, eventName, logMsg string, err error) {
	if err == nil || eventName == "" {
		return
	}

	msg := err.Error()
	if len(msg) > maskedErrMaxBytes {
		// NOTE: this could sometimes truncate runes in the middle of a multi-byte character.
		// This is a best effort and we're not worried about it.
		msg = msg[:maskedErrMaxBytes] + "…"
	}

	AddSpanEvent(ctx, eventName,
		attribute.String("error.message", msg),
	)
	rlog.ErrorAttrs(ctx, logMsg,
		slog.String("diagnostic", msg),
		slog.Any("err", err),
	)
}
