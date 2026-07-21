package client

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
)

func TestCheapestCatalogModel(t *testing.T) {
	t.Run("prefers cheapest priced model", func(t *testing.T) {
		expensive := catalog.Model{Slug: "big", InputCost: new(1.0), OutputCost: new(1.0)}
		cheap := catalog.Model{Slug: "small", InputCost: new(0.1), OutputCost: new(0.1)}

		model, err := cheapestCatalogModel([]catalog.Model{expensive, cheap})
		require.NoError(t, err)
		require.Equal(t, "small", model.Slug)
	})

	t.Run("falls back to first model with slug", func(t *testing.T) {
		first := catalog.Model{Slug: "first"}
		second := catalog.Model{Slug: "second"}

		model, err := cheapestCatalogModel([]catalog.Model{first, second})
		require.NoError(t, err)
		require.Equal(t, "first", model.Slug)
	})

	t.Run("empty catalog", func(t *testing.T) {
		_, err := cheapestCatalogModel(nil)
		require.ErrorIs(t, err, errors.ErrNoCatalogModels)
	})

	t.Run("no models with slug", func(t *testing.T) {
		_, err := cheapestCatalogModel([]catalog.Model{{Name: "no-slug"}})
		require.ErrorIs(t, err, errors.ErrNoCatalogModels)
	})
}
