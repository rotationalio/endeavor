package api_test

// Unit tests for APIv2 request parsing helpers.

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// ParseULID
//=============================================================================

// TestParseULID verifies required ULID path and query parsing helpers.
func TestParseULID(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		id := ulid.Make()
		parsed, err := api.ParseULID("id", id.String())
		require.NoError(t, err)
		require.Equal(t, id, parsed)
	})

	t.Run("Empty", func(t *testing.T) {
		_, err := api.ParseULID("id", "")
		require.Error(t, err)
		require.Equal(t, "missing id: this field is required", err.Error())
	})

	t.Run("Whitespace", func(t *testing.T) {
		_, err := api.ParseULID("id", "   ")
		require.Error(t, err)
		require.Equal(t, "missing id: this field is required", err.Error())
	})

	t.Run("Invalid", func(t *testing.T) {
		_, err := api.ParseULID("id", "not-a-ulid")
		require.Error(t, err)
		require.Equal(t, "invalid field id: must be a valid ULID", err.Error())
	})
}

//=============================================================================
// ParseOptionalULID
//=============================================================================

// TestParseOptionalULID verifies optional ULID parsing when values may be omitted.
func TestParseOptionalULID(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		id, ok, err := api.ParseOptionalULID("provider_id", "")
		require.NoError(t, err)
		require.False(t, ok)
		require.True(t, id.IsZero())
	})

	t.Run("Valid", func(t *testing.T) {
		want := ulid.Make()
		id, ok, err := api.ParseOptionalULID("provider_id", want.String())
		require.NoError(t, err)
		require.True(t, ok)
		require.Equal(t, want, id)
	})

	t.Run("Invalid", func(t *testing.T) {
		_, ok, err := api.ParseOptionalULID("provider_id", "bad")
		require.Error(t, err)
		require.False(t, ok)
		require.Equal(t, "invalid field provider_id: must be a valid ULID", err.Error())
	})
}
