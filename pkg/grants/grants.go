// Package grants defines helpers to create new [models.Grant] rows and create
// [Vero] verification tokens. Grant kinds are defined in [enum.GrantKind].
package grants

import (
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// New Returns a new [models.Grant] row and public verification token that expires
// after a time or number of uses. ttl must be greater than zero. If maxUses is
// not positive, it will be set to 1.
func New(grantKind enum.GrantKind, resourceID ulid.ULID, ttl time.Duration, maxUses int) (grant *models.Grant, publicToken string, err error) {
	if ttl <= 0 {
		return nil, "", fmt.Errorf("grants: %w", errors.ErrGrantInvalidTTL)
	}

	grantID := ulid.MakeSecure()
	expires := time.Now().UTC().Add(ttl)

	vt, stok, err := Vero(grantID, expires)
	if err != nil {
		return nil, "", err
	}
	publicToken = vt.String()

	signedBytes, err := stok.MarshalBinary()
	if err != nil {
		return nil, "", fmt.Errorf("grants: marshal signed token: %w", err)
	}

	grant = &models.Grant{
		BaseModel:   models.BaseModel{ID: grantID},
		GrantKind:   grantKind,
		ResourceID:  resourceID,
		SignedToken: signedBytes,
		ExpiresAt:   expires,
		MaxUses:     maxUses,
		UseCount:    0,
	}
	return grant, publicToken, nil
}
