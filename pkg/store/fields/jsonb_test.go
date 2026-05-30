package fields_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/store/fields"
)

func TestJSONB_CleanHash(t *testing.T) {
	t.Run("StableKeyOrder", func(t *testing.T) {
		alpha := []byte(`{"a":1,"b":2}`)
		bravo := []byte(`{"b":2,"a":1}`)
		require.Equal(t, JSONB(alpha).Normalize(), JSONB(bravo).Normalize(), "expected equal canonical bytes:\n%q\n%q", alpha, bravo)
	})

	t.Run("Empty", func(t *testing.T) {
		require.Nil(t, JSONB(nil).Normalize(), "expected nil input to return nil")
		require.Nil(t, JSONB([]byte{}).Normalize(), "expected empty input to return nil")
	})

	t.Run("InvalidJSON", func(t *testing.T) {
		invalid := []byte(`{"a":1,"b":2,}`)
		require.Equal(t, invalid, JSONB(invalid).Normalize(), "expected invalid input to return unchanged bytes:\n%q", invalid)
	})
}
