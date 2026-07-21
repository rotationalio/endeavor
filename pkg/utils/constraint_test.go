package utils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/utils"
)

func TestInt32Restricted(t *testing.T) {
	t.Run("Min", func(t *testing.T) {
		constraint := &utils.Int32Constraint{Min: &[]int32{10}[0]}
		require.True(t, constraint.IsRestricted(5))
		require.False(t, constraint.IsRestricted(15))
	})
	t.Run("Max", func(t *testing.T) {
		constraint := &utils.Int32Constraint{Max: &[]int32{10}[0]}
		require.True(t, constraint.IsRestricted(15))
		require.False(t, constraint.IsRestricted(5))
	})
}

func TestFloatRestricted(t *testing.T) {
	t.Run("Min", func(t *testing.T) {
		constraint := &utils.FloatConstraint{Min: &[]float64{10.0}[0]}
		require.True(t, constraint.IsRestricted(5.0))
		require.False(t, constraint.IsRestricted(15.0))
	})
	t.Run("Max", func(t *testing.T) {
		constraint := &utils.FloatConstraint{Max: &[]float64{10.0}[0]}
		require.True(t, constraint.IsRestricted(15.0))
		require.False(t, constraint.IsRestricted(5.0))
	})
}
