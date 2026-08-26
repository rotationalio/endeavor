package oauth

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	endeavorerrors "go.rtnl.ai/endeavor/pkg/errors"
)

//=============================================================================
// Recovery Actions
//=============================================================================

// Only registration and authorization failures are converted to caller-facing
// recovery actions; unrelated failures remain ordinary errors.
func TestActionForClassifiesWrappedOAuthFailures(t *testing.T) {
	// Assert the recovery action for each relevant OAuth failure category.
	require.Equal(t, ActionRegistration, ActionFor(fmt.Errorf("configure client: %w", endeavorerrors.ErrOAuthClientIDRequired)))
	require.Equal(t, ActionRegistration, ActionFor(fmt.Errorf("register client: %w", endeavorerrors.ErrOAuthRegistrationRequired)))
	require.Equal(t, ActionNone, ActionFor(fmt.Errorf("registration unavailable: %w", endeavorerrors.ErrOAuthDynamicRegistration)))
	require.Equal(t, ActionAuthorization, ActionFor(fmt.Errorf("refresh grant: %w", endeavorerrors.ErrOAuthTokenRequired)))
	require.Equal(t, ActionNone, ActionFor(fmt.Errorf("network unavailable")))
	require.Equal(t, ActionNone, ActionFor(nil))
}
