package paging_test

// Unit tests for APIv2 pagination helpers.

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
)

//=============================================================================
// PageQuery Normalize
//=============================================================================

// TestPageQueryNormalize verifies defaulting, clamping, and bounds for list query pagination.
func TestPageQueryNormalize(t *testing.T) {
	t.Run("Defaults", func(t *testing.T) {
		q := &paging.PageQuery{}
		q.Normalize()
		require.Equal(t, paging.DefaultPageSize, q.PageSize)
		require.Equal(t, 0, q.Offset)
	})

	t.Run("ClampsMaxPageSize", func(t *testing.T) {
		q := &paging.PageQuery{PageSize: paging.MaxPageSize + 1}
		q.Normalize()
		require.Equal(t, paging.MaxPageSize, q.PageSize)
	})

	t.Run("NegativeOffset", func(t *testing.T) {
		q := &paging.PageQuery{Offset: -1}
		q.Normalize()
		require.Equal(t, 0, q.Offset)
	})

	t.Run("PreservesValidValues", func(t *testing.T) {
		q := &paging.PageQuery{PageSize: 10, Offset: 3}
		q.Normalize()
		require.Equal(t, 10, q.PageSize)
		require.Equal(t, 3, q.Offset)
	})
}

//=============================================================================
// NewPage
//=============================================================================

// TestNewPage verifies list response page metadata is derived from a normalized query.
func TestNewPage(t *testing.T) {
	t.Run("NilQuery", func(t *testing.T) {
		page := paging.NewPage(nil)
		require.Equal(t, paging.DefaultPageSize, page.PageSize)
		require.Equal(t, 0, page.Offset)
	})

	t.Run("MaxPageSize", func(t *testing.T) {
		q := &paging.PageQuery{PageSize: paging.MaxPageSize + 1, Offset: -1}
		page := paging.NewPage(q)
		require.Equal(t, paging.MaxPageSize, page.PageSize)
		require.Equal(t, 0, page.Offset)
	})

	t.Run("ZeroPageSize", func(t *testing.T) {
		q := &paging.PageQuery{PageSize: 0, Offset: 1}
		page := paging.NewPage(q)
		require.Equal(t, paging.DefaultPageSize, page.PageSize)
		require.Equal(t, 1, page.Offset)
	})
}
