package mcp

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

// TestTransportLikelyEndedSession covers transportLikelyEndedSession.
func TestTransportLikelyEndedSession(t *testing.T) {
	t.Parallel()

	sseErr := errors.New(`calling "tools/call": client is closing: standalone SSE stream: exceeded 5 retries without progress`)
	tcpErr := errors.New(`connection closed: calling "tools/call": EOF`)

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "canceled", err: context.Canceled, want: false},
		{name: "deadline", err: context.DeadlineExceeded, want: false},
		{name: "random", err: errors.New("invalid tool arguments"), want: false},
		{name: "sse_retries", err: sseErr, want: true},
		{name: "tools_call_closed", err: tcpErr, want: true},
		{name: "wrapped_sse", err: fmt.Errorf("outer: %w", sseErr), want: true},
		{name: "joined", err: errors.Join(errors.New("x"), sseErr), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := transportLikelyEndedSession(tt.err); got != tt.want {
				t.Fatalf("transportLikelyEndedSession() = %v, want %v (err=%v)", got, tt.want, tt.err)
			}
		})
	}
}
