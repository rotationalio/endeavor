package mcp

import (
	"context"
	"fmt"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/horizon/provider"
)

//=============================================================================
// Actionable MCP Errors
//=============================================================================

// OAuth failures become the small actionable error surface exposed by MCP.
func TestMapOAuthErrorClassifiesRequiredAction(t *testing.T) {
	// Assert that registration and authorization failures preserve their recovery action.
	require.ErrorIs(t, mapOAuthError(fmt.Errorf("client setup: %w", errors.ErrOAuthClientIDRequired)), ErrRegistrationRequired)
	require.ErrorIs(t, mapOAuthError(fmt.Errorf("grant lookup: %w", errors.ErrOAuthTokenRequired)), ErrOAuthRequired)

	// Assert that unrelated errors remain available to the caller.
	original := errors.New("remote server unavailable")
	require.ErrorIs(t, mapOAuthError(original), original)
}

// Refresh status is derived from the actionable error category without storing
// provider-specific error text on the integration.
func TestIntegrationStatusMapsConnectivityAndOAuthFailures(t *testing.T) {
	// Assert that each refresh failure has the expected persisted status.
	require.Equal(t, provider.StatusConnected, integrationStatus(nil))
	require.Equal(t, provider.StatusRegRequired, integrationStatus(fmt.Errorf("configure: %w", errors.ErrOAuthRegistrationRequired)))
	require.Equal(t, provider.StatusError, integrationStatus(fmt.Errorf("configure: %w", errors.ErrOAuthDynamicRegistration)))
	require.Equal(t, provider.StatusAuthRequired, integrationStatus(fmt.Errorf("token: %w", errors.ErrOAuthTokenRequired)))
	require.Equal(t, provider.StatusDisconnected, integrationStatus(context.DeadlineExceeded))
	require.Equal(t, provider.StatusDisconnected, integrationStatus(&net.DNSError{IsTimeout: true}))
	require.Equal(t, provider.StatusError, integrationStatus(errors.New("invalid remote catalog")))
}
