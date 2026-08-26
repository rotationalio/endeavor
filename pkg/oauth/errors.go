package oauth

import "go.rtnl.ai/endeavor/pkg/errors"

// Action identifies the user action, if any, required to recover from an
// OAuth failure.
type Action uint8

const (
	ActionNone Action = iota
	ActionRegistration
	ActionAuthorization
)

// Classifies only OAuth failures that require caller action. Callback protocol
// and retryable provider failures remain ordinary errors for their boundaries
// to handle.
func ActionFor(err error) Action {
	switch {
	case errors.In(
		err,
		errors.ErrOAuthClientIDRequired,
		errors.ErrOAuthRegistrationRequired,
	):
		return ActionRegistration
	case errors.In(err, errors.ErrOAuthTokenRequired):
		return ActionAuthorization
	default:
		return ActionNone
	}
}
