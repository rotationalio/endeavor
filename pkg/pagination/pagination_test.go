package pagination_test

import (
	"testing"

	pg "github.com/rotationalio/endeavor/pkg/pagination"
	"github.com/stretchr/testify/require"
)

func TestPagination(t *testing.T) {
	t.Run("TestNewCursor", func(t *testing.T) {
		cursor := pg.New("abc", "def", 10)
		token, err := cursor.Token()
		require.NoError(t, err, "could not generate token from cursor")
		require.NotEmpty(t, token, "token should not be empty")

		parsed, err := pg.Parse(token)
		require.NoError(t, err, "could not parse token")
		require.Equal(t, cursor.StartIndex, parsed.StartIndex, "start index should match")
		require.Equal(t, cursor.EndIndex, parsed.EndIndex, "end index should match")
		require.Equal(t, cursor.PageSize, parsed.PageSize, "page size should match")
		expired, err := parsed.IsExpired()
		require.NoError(t, err, "could not check if cursor is expired")
		require.False(t, expired, "cursor should not be expired immediately after creation")
	})

	t.Run("TestExpiredCursor", func(t *testing.T) {
		cursor := pg.New("abc", "def", 10)
		cursor.ExpiresAt = cursor.ExpiresAt.Add(-1 * pg.CursorDuration) // Set to past
		_, err := cursor.Token()
		require.ErrorIs(t, err, pg.ErrCursorExpired, "should return cursor expired error")
	})

	t.Run("TestUnparsableToken", func(t *testing.T) {
		_, err := pg.Parse("invalid-token")
		require.ErrorIs(t, err, pg.ErrUnparsableToken, "should return unparsable token error")
	})
}
