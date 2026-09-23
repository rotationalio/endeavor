package telemetry

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/x/rlog"
)

// Ensures that a [levelHandler] added to a multi-handler correctly filters log
// records based on the configured level.
func TestLevelHandlerWithMultiHandler(t *testing.T) {
	previousLevel := rlog.Level()
	t.Cleanup(func() { rlog.SetLevel(previousLevel) })
	rlog.SetLevel(slog.LevelInfo)

	var stdout, secondary bytes.Buffer
	stdoutHandler := slog.NewTextHandler(&stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	secondaryHandler := &levelHandler{
		wrapped: slog.NewTextHandler(&secondary, nil),
		level:   rlog.Level,
	}
	logger := slog.New(slog.NewMultiHandler(stdoutHandler, secondaryHandler))

	logger.Log(context.Background(), slog.LevelDebug, "hidden")
	require.Empty(t, stdout.String())
	require.Empty(t, secondary.String())

	logger.Log(context.Background(), slog.LevelInfo, "shown")
	require.Contains(t, stdout.String(), "msg=shown")
	require.Contains(t, secondary.String(), "msg=shown")

	rlog.SetLevel(slog.LevelError)
	secondary.Reset()
	logger.Log(context.Background(), slog.LevelInfo, "hidden after level change")
	require.Empty(t, secondary.String())
}
