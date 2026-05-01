// Package grants_test holds external tests for [go.rtnl.ai/endeavor/pkg/grants].
package grants_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/grants"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// TestMintGrant_invalidTTL verifies MintGrant rejects non-positive TTL values.
func TestMintGrant_invalidTTL(t *testing.T) {
	t.Parallel()

	// TTL exactly zero must fail.
	_, _, err := grants.MintGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), 0, 1)
	require.ErrorIs(t, err, apperrors.ErrGrantInvalidTTL)

	// Negative TTL must also fail.
	_, _, err = grants.MintGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), -time.Hour, 1)
	require.ErrorIs(t, err, apperrors.ErrGrantInvalidTTL)
}

// TestMintGrant_smoke checks a happy-path mint: ids, normalized max uses, and token material.
func TestMintGrant_smoke(t *testing.T) {
	t.Parallel()

	resourceID := ulid.MakeSecure()

	// Mint with MaxUses 0 — [models.Grant.Prepare] clamps to at least one redeem.
	row, publicTok, err := grants.MintGrant(enum.GrantKindMediaServe, resourceID, time.Hour, 0)
	require.NoError(t, err)
	require.IsType(t, (*models.Grant)(nil), row)

	// Grant id is allocated and embedded in the Vero material.
	require.False(t, row.ID.IsZero())

	// Row points at the requested resource.
	require.Equal(t, resourceID, row.ResourceID)

	// MaxUses is clamped to at least 1 on persist ([models.Grant.Prepare]).
	_, err = row.Prepare()
	require.NoError(t, err)
	require.Equal(t, 1, row.MaxUses)

	// Caller gets a non-empty public verification token and persisted signed bytes.
	require.NotEmpty(t, publicTok)
	require.NotEmpty(t, row.SignedToken)
}
