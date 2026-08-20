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

// ActionFor classifies only OAuth failures that require a caller action.
// Callback protocol failures remain ordinary errors and are handled by the
// callback boundary.
func ActionFor(err error) Action {
	switch {
	case errors.In(err, errors.ErrOAuthClientIDRequired, errors.ErrOAuthDynamicRegistration):
		return ActionRegistration
	case errors.In(err, errors.ErrOAuthTokenRequired):
		return ActionAuthorization
	default:
		return ActionNone
	}
}
