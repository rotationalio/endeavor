//go:build legacy_v1

// FIXME: (v2-store) media/serve is disabled in default builds until fully migrated.

package mediaserve

import (
	"go.rtnl.ai/endeavor/pkg/errors"
)

//===========================================================================
// Errors and redeem classification
//===========================================================================

// ErrLinkUnavailable is returned to API layers when a download link should be
// treated as missing or expired for the client (map to HTTP 404).
var ErrLinkUnavailable = errors.New("mediaserve: download link is not available")

// classifyRedeem turns expected “bad link” grant errors into [ErrLinkUnavailable]
// so HTTP handlers can return 404 without leaking details. Other errors pass through.
func classifyRedeem(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, errors.ErrGrantNotFound),
		errors.Is(err, errors.ErrGrantTokenInvalid),
		errors.Is(err, errors.ErrGrantExpired),
		errors.Is(err, errors.ErrGrantExhausted):
		return errors.Join(ErrLinkUnavailable, err)
	default:
		return err
	}
}
