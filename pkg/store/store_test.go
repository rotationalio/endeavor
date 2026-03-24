package store_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store"
)

func TestOpenHonuTemporarilyDisabled(t *testing.T) {
	_, err := store.Open("honu://trtl.time.rtnl.ai")
	require.Error(t, err)
	require.Contains(t, err.Error(), "honu backend is temporarily disabled")
}
