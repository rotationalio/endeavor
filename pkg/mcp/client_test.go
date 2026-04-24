package mcp

import (
	"context"
	"errors"
	"fmt"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"go.rtnl.ai/endeavor/pkg/mcp/session"
)

// TestTransportLikelyEndedSession covers [transportLikelyEndedSession] classification for
// tool-call transport errors vs benign errors (cancel, deadline, unrelated messages).
func TestTransportLikelyEndedSession(t *testing.T) {
	t.Parallel()

	// Setup: representative errors from streamable MCP tool calls and control cases.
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

	// Exercise: each case should classify consistently for CallTool retry logic.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := transportLikelyEndedSession(tt.err); got != tt.want {
				t.Fatalf("transportLikelyEndedSession() = %v, want %v (err=%v)", got, tt.want, tt.err)
			}
		})
	}
}

// TestClient_sessionHolder_nilSessionRLock ensures a zero [Client] gets [session.ErrNoLiveSession]
// from [session.RunWithSessionRLock] when nothing is connected, and that [errNoClientSessionIfNoLive]
// maps it to [ErrNoClientSession] (same as list/get RPC paths).
func TestClient_sessionHolder_nilSessionRLock(t *testing.T) {
	t.Parallel()

	c := &Client{}

	_, err := session.RunWithSessionRLock(&c.session, func(*mcpsdk.ClientSession) (int, error) {
		return 1, nil
	})
	if !errors.Is(err, session.ErrNoLiveSession) {
		t.Fatalf("RunWithSessionRLock: err = %v", err)
	}
	if !errors.Is(errNoClientSessionIfNoLive(err), ErrNoClientSession) {
		t.Fatalf("errNoClientSessionIfNoLive: err = %v", errNoClientSessionIfNoLive(err))
	}
}
