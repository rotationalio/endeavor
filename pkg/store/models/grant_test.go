package models_test

import (
	"testing"
	"testing/synctest"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestGrantCRUDConformance verifies Grant satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestGrantCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*models.Grant]{
		Table:  "grants",
		Create: suite.NewGrant,
		Update: suite.UpdateGrant,
	})
}

// TestNewGrant_invalidTTL verifies [models.NewGrant] rejects non-positive TTL values.
func TestNewGrant_invalidTTL(t *testing.T) {
	t.Parallel()

	// TTL exactly zero must fail.
	_, _, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), 0, 1)
	require.ErrorIs(t, err, apperrors.ErrGrantInvalidTTL)

	// Negative TTL must also fail.
	_, _, err = models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), -time.Hour, 1)
	require.ErrorIs(t, err, apperrors.ErrGrantInvalidTTL)
}

// TestNewGrant_smoke checks a happy-path mint: ids, normalized max uses, and token material.
func TestNewGrant_smoke(t *testing.T) {
	t.Parallel()

	resourceID := ulid.MakeSecure()

	// Mint with MaxUses 0 — [models.Grant.Prepare] clamps to at least one redeem.
	row, publicTok, err := models.NewGrant(enum.GrantKindMediaServe, resourceID, time.Hour, 0)
	require.NoError(t, err)
	require.IsType(t, (*models.Grant)(nil), row)

	// Grant id is allocated and embedded in the Vero material.
	require.False(t, row.ID.IsZero())

	// Row points at the requested resource.
	require.Equal(t, resourceID, row.ResourceID)

	// MaxUses is clamped to at least 1 on persist ([models.Grant.Prepare]).
	row.Prepare(tidal.Create)
	require.NoError(t, err)
	require.Equal(t, 1, row.MaxUses)

	// Caller gets a non-empty public verification token and persisted signed bytes.
	require.NotEmpty(t, publicTok)
	require.NotEmpty(t, row.SignedToken)
}

// TestGrant_Vero covers success, invalid input, token round-trip, and uniqueness.
func TestGrant_Vero(t *testing.T) {
	t.Parallel()

	t.Run("valid input produces fresh tokens and round-trips ID", func(t *testing.T) {
		// Generate a secure ULID to identify the grant.
		id := ulid.MakeSecure()

		// Set expiry to 90 minutes from now (UTC).
		exp := time.Now().UTC().Add(90 * time.Minute)
		g := &models.Grant{BaseModel: tidal.BaseModel{ID: id}}

		// Attempt to mint a verification token and signed token.
		vt, st, err := g.Vero(exp)
		require.NoError(t, err, "Vero failed unexpectedly")
		require.NotNil(t, vt, "expected non-nil verification token")
		require.NotNil(t, st, "expected non-nil signed token")
		require.NotEmpty(t, vt.String(), "expected non-empty verification token string")

		// SignedToken embeds [vero.Token]: record id and expiry are carried on the struct.
		rawID, err := id.MarshalBinary()
		require.NoError(t, err)
		require.Equal(t, rawID, st.RecordID, "token round-trips grant id")

		// Assert that expiry matches, allowing up to 1s clock skew.
		require.WithinDuration(t, exp, st.Expiration.UTC(), time.Second, "expiry should round-trip")
	})

	t.Run("invalid ULID returns error", func(t *testing.T) {
		// Use a zero-valued ULID, which should be invalid.
		var g models.Grant
		exp := time.Now().UTC().Add(time.Hour)

		// Vero should fail on zero ULID.
		vt, st, err := g.Vero(exp)
		require.Error(t, err, "expected error for zero ULID")
		require.Nil(t, vt, "nil verification token on failure")
		require.Nil(t, st, "nil signed token on failure")
	})

	t.Run("different IDs produce distinct tokens", func(t *testing.T) {
		// Set expiry 1 hour from now (UTC).
		exp := time.Now().UTC().Add(time.Hour)

		// Generate two different grant ULIDs.
		id1 := ulid.MakeSecure()
		id2 := ulid.MakeSecure()
		g1 := &models.Grant{BaseModel: tidal.BaseModel{ID: id1}}
		g2 := &models.Grant{BaseModel: tidal.BaseModel{ID: id2}}

		// Mint distinct tokens for each ID.
		vt1, st1, err1 := g1.Vero(exp)
		vt2, st2, err2 := g2.Vero(exp)

		require.NoError(t, err1)
		require.NoError(t, err2)

		// Verification token strings should differ for different ULIDs.
		require.NotEqual(t, vt1.String(), vt2.String(), "distinct ids produce distinct verification tokens")

		sb1, err := st1.MarshalBinary()
		require.NoError(t, err)
		sb2, err := st2.MarshalBinary()
		require.NoError(t, err)

		// Serialized signed tokens should differ for different ULIDs.
		require.NotEqual(t, sb1, sb2, "distinct ids produce distinct signed tokens")
	})
}

// TestGrantIDFromToken verifies token parsing returns the embedded grant id.
func TestGrantIDFromToken(t *testing.T) {
	t.Parallel()

	grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), time.Hour, 1)
	require.NoError(t, err)

	grantID, err := models.GrantIDFromToken(rawToken)
	require.NoError(t, err)
	require.Equal(t, grant.ID, grantID)

	_, err = models.GrantIDFromToken("not-a-token")
	require.ErrorIs(t, err, apperrors.ErrGrantTokenInvalid)
}

// TestGrant_Redeem verifies in-memory redemption rules without database I/O.
func TestGrant_Redeem(t *testing.T) {
	t.Parallel()

	t.Run("valid token advances use count", func(t *testing.T) {
		grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), time.Hour, 2)
		require.NoError(t, err)

		red, deleteRow, err := grant.Redeem(rawToken)
		require.NoError(t, err)
		require.False(t, deleteRow)
		require.Equal(t, 1, red.UseCount)
		require.Equal(t, 1, grant.UseCount)
	})

	t.Run("final use requests row delete", func(t *testing.T) {
		grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), time.Hour, 1)
		require.NoError(t, err)

		red, deleteRow, err := grant.Redeem(rawToken)
		require.NoError(t, err)
		require.True(t, deleteRow)
		require.Equal(t, 1, red.UseCount)
	})

	t.Run("invalid token", func(t *testing.T) {
		grant, _, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), time.Hour, 1)
		require.NoError(t, err)

		_, _, err = grant.Redeem("not-a-token")
		require.ErrorIs(t, err, apperrors.ErrGrantTokenInvalid)
	})

	t.Run("expired grant", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), time.Millisecond, 1)
			require.NoError(t, err)

			time.Sleep(2 * time.Millisecond)

			_, _, err = grant.Redeem(rawToken)
			require.ErrorIs(t, err, apperrors.ErrGrantExpired)
		})
	})

	t.Run("exhausted grant", func(t *testing.T) {
		grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), time.Hour, 1)
		require.NoError(t, err)
		grant.UseCount = 1

		_, _, err = grant.Redeem(rawToken)
		require.ErrorIs(t, err, apperrors.ErrGrantExhausted)
	})

	t.Run("token for different grant id", func(t *testing.T) {
		_, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), time.Hour, 1)
		require.NoError(t, err)

		other, _, err := models.NewGrant(enum.GrantKindMediaServe, ulid.MakeSecure(), time.Hour, 1)
		require.NoError(t, err)

		_, _, err = other.Redeem(rawToken)
		require.ErrorIs(t, err, apperrors.ErrGrantNotFound)
	})
}
