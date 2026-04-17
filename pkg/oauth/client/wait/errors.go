package wait

import (
	"errors"
	"strings"
)

// IdPQueryError records the raw OAuth 2.0 "error" query parameter from the authorization server
// redirect. It is joined with [ErrAuthorizationFromIdP] for typed inspection.
type IdPQueryError struct {
	QueryValue string
}

// Error implements [error].
func (e *IdPQueryError) Error() string {
	v := strings.TrimSpace(e.QueryValue)
	if v == "" {
		return "oauth: idp error parameter empty"
	}
	return "oauth: idp error: " + v
}

var (
	ErrAuthorizationFromIdP     = errors.New("oauth: authorization error from idp")
	ErrAuthorizationTimedOut    = errors.New("oauth: authorization timed out")
	ErrAuthorizeURLMissingState = errors.New("oauth: authorization URL missing state parameter")
	ErrMissingCode              = errors.New("oauth: missing authorization code")
	ErrStateMismatch            = errors.New("oauth: state mismatch")
	ErrUnknownOrExpiredState    = errors.New("oauth: unknown or expired state")
)
