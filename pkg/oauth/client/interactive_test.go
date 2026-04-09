package client_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
)

// Interactive context tests mirror the MCP workspace “sign in” job (browser OAuth allowed).

// TestInteractive_roundTrip marks and observes interactive context for browser OAuth paths.
func TestInteractive_roundTrip(t *testing.T) {
	ctx := context.Background()
	require.False(t, oauthclient.InteractiveAllowed(ctx))

	ctx2 := oauthclient.WithInteractive(ctx)
	require.True(t, oauthclient.InteractiveAllowed(ctx2))
	require.False(t, oauthclient.InteractiveAllowed(ctx), "parent context must stay non-interactive")
}
