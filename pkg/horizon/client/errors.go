package client

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	openaigo "github.com/openai/openai-go/v3"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// The max length of a provider error message returned to the user.
const providerErrorLimit = 64

// Preserves the full Provider failure while exposing a bounded message to
// callers and retaining the original error chain.
type providerError struct {
	err  error
	full string
}

// Error returns the bounded Provider failure message.
func (e *providerError) Error() string {
	return truncateError(e.full, providerErrorLimit)
}

// Returns the complete Provider failure message for diagnostics.
func (e *providerError) FullString() string {
	return e.full
}

// Exposes the original Provider failure for errors.Is and errors.As.
func (e *providerError) Unwrap() error {
	return e.err
}

// Wraps a Provider failure with an operation and status-prefixed full message.
func newProviderError(err error, operation string) error {
	if err == nil {
		return nil
	}

	var apiErr *openaigo.Error
	if errors.As(err, &apiErr) && apiErr.StatusCode != 0 {
		return &providerError{
			err:  err,
			full: fmt.Sprintf("%s: %d: %s", operation, apiErr.StatusCode, apiErr.Message),
		}
	}

	return &providerError{
		err:  err,
		full: fmt.Sprintf("%s: error: %s", operation, err.Error()),
	}
}

// Limits a message to max Unicode characters without splitting UTF-8.
func truncateError(message string, max int) string {
	if utf8.RuneCountInString(message) <= max {
		return message
	}

	return string([]rune(message)[:max])
}

// Returns a complete diagnostic message when the error provides one.
func fullErrorString(err error) string {
	if err == nil {
		return ""
	}

	var full interface{ FullString() string }
	if errors.As(err, &full) {
		return full.FullString()
	}
	return err.Error()
}

// Records both full and caller-visible Provider error messages.
func logProviderError(ctx context.Context, err error) {
	if err == nil {
		return
	}

	full := fullErrorString(err)
	teltrace.AddSpanEvent(ctx, "horizon.provider.error",
		attrs.String("horizon.provider.error.full", full),
		attrs.String("horizon.provider.error.returned", truncateError(full, providerErrorLimit)),
	)
}
