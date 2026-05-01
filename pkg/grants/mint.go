// Package grants defines kinds of Vero-backed capability grants, row types for
// Postgres, and helpers to mint verification pairs and full grant rows ([MintGrant]).
// Feature packages embed a grant id in the public token and persist the matching
// signed server state in the grants table.
package grants

import (
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// MintGrant chooses a new grant id, validates ttl, mints the Vero pair, and returns
// a [models.Grant] row ready for [store.Store.CreateGrant] plus the public verification
// token string for URLs. Callers must validate resource ids and other kind-specific
// inputs before invoking MintGrant.
func MintGrant(grantKind enum.GrantKind, resourceID ulid.ULID, ttl time.Duration, maxUses int) (*models.Grant, string, error) {
	if ttl <= 0 {
		return nil, "", fmt.Errorf("grants: %w", errors.ErrGrantInvalidTTL)
	}

	grantID := ulid.MakeSecure()
	expires := time.Now().UTC().Add(ttl)

	vt, stok, err := MintVeroPair(grantID, expires)
	if err != nil {
		return nil, "", err
	}

	signedBytes, err := stok.MarshalBinary()
	if err != nil {
		return nil, "", fmt.Errorf("grants: marshal signed token: %w", err)
	}

	row := &models.Grant{
		BaseModel:   models.BaseModel{ID: grantID},
		GrantKind:   grantKind,
		ResourceID:  resourceID,
		SignedToken: signedBytes,
		ExpiresAt:   expires,
		MaxUses:     maxUses,
		UseCount:    0,
	}
	return row, vt.String(), nil
}
