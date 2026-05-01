package grants

import (
	"fmt"
	"time"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/vero"
)

// Vero returns the public verification token and signed server token for
// the given [models.Grant.ID] and expiry.
func Vero(grantID ulid.ULID, expires time.Time) (vero.VerificationToken, *vero.SignedToken, error) {
	// Marshal grant id bytes for use as the Vero record id.
	rawID, err := grantID.MarshalBinary()
	if err != nil {
		return nil, nil, fmt.Errorf("grants: grant id: %w", err)
	}

	// Build the unsigned Vero token with wall-clock expiry.
	tok, err := vero.New(rawID, expires)
	if err != nil {
		return nil, nil, fmt.Errorf("grants: vero token: %w", err)
	}

	// Sign to split public verification token vs server-held material.
	vt, st, err := tok.Sign()
	if err != nil {
		return nil, nil, fmt.Errorf("grants: sign token: %w", err)
	}
	return vt, st, nil
}
