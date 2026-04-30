// Package contentpath_test covers [contentpath.RelPathFromHex] and related
// digest-to-path rules used by blob backends.
package contentpath_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs/internal/contentpath"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
)

// TestRelPathFromHex checks the xx/yy/<fullhex> layout for a valid digest and
// that both rejection paths return [apperrors.ErrInvalidBlobSHA256Hex].
func TestRelPathFromHex(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		const hexLower = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
		const wantRelPath = "9f/86/9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
		got, err := contentpath.RelPathFromHex(hexLower)
		require.NoError(t, err)
		require.Equal(t, wantRelPath, got)
	})

	t.Run("wrong length", func(t *testing.T) {
		_, err := contentpath.RelPathFromHex(strings.Repeat("a", 63))
		require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)
	})

	t.Run("invalid hex", func(t *testing.T) {
		_, err := contentpath.RelPathFromHex(strings.Repeat("g", 64))
		require.ErrorIs(t, err, apperrors.ErrInvalidBlobSHA256Hex)
	})
}
