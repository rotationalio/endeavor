// Package grants_test holds external tests for [grants.MintVeroPair]. Enum
// round-trips for [enum.GrantKind] are covered by enumify-generated tests in pkg/enum.
package grants_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/grants"
	"go.rtnl.ai/ulid"
)

// TestMintVeroPair covers success, invalid input, token round-trip, and uniqueness.
func TestMintVeroPair(t *testing.T) {
	t.Parallel()

	t.Run("valid input produces fresh tokens and round-trips ID", func(t *testing.T) {
		// Generate a secure ULID to identify the grant.
		id := ulid.MakeSecure()
		// Set expiry to 90 minutes from now (UTC).
		exp := time.Now().UTC().Add(90 * time.Minute)

		// Attempt to mint a verification token and signed token.
		vt, st, err := grants.MintVeroPair(id, exp)
		require.NoError(t, err, "MintVeroPair failed unexpectedly")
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
		var zero ulid.ULID
		exp := time.Now().UTC().Add(time.Hour)

		// MintVeroPair should fail on zero ULID.
		vt, st, err := grants.MintVeroPair(zero, exp)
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

		// Mint distinct tokens for each ID.
		vt1, st1, err1 := grants.MintVeroPair(id1, exp)
		vt2, st2, err2 := grants.MintVeroPair(id2, exp)

		require.NoError(t, err1)
		require.NoError(t, err2)
		// Verification token strings should differ for different ULIDs.
		require.NotEqual(t, vt1.String(), vt2.String(), "distinct ids produce distinct verification tokens")
		// Serialized signed tokens should differ for different ULIDs.
		sb1, err := st1.MarshalBinary()
		require.NoError(t, err)
		sb2, err := st2.MarshalBinary()
		require.NoError(t, err)
		require.NotEqual(t, sb1, sb2, "distinct ids produce distinct signed tokens")
	})
}
