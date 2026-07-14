package suite

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/tidal"
)

// AssertBaseModelPrepared verifies a BaseModel was prepared for op.
func AssertBaseModelPrepared(tb testing.TB, base *tidal.BaseModel, op tidal.Operation) {
	tb.Helper()

	require.False(tb, base.ID.IsZero(), "ID should be set but is %q", base.ID)
	require.False(tb, base.Created.IsZero(), "Created should be set but is %q", base.Created)
	require.False(tb, base.Modified.IsZero(), "Modified should be set but is %q", base.Modified)

	if op == tidal.Create {
		require.Equal(tb, base.Created, base.Modified, "Created and Modified should be the same on create")
	}

	if op == tidal.Update {
		require.True(tb, base.Modified.After(base.Created), "Modified should be after than Created on update")
	}
}
