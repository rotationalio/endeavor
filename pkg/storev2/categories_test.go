package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// Category
//=============================================================================

// TestCategoryCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestCategoryCRUDRoundTrip() {
	ctx := s.Context()

	category := suite.NewCategory()
	require.NoError(s.T(), s.Store.CreateCategory(ctx, category))
	require.False(s.T(), category.ID.IsZero())

	rows, err := s.Store.ListCategories(ctx, (&filter.Filter{}).Where("id", filter.Eq, category.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualCategory(category, rows[0]))

	retrieved, err := s.Store.RetrieveCategory(ctx, category.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualCategory(category, retrieved))

	suite.UpdateCategory(retrieved)
	require.NoError(s.T(), s.Store.UpdateCategory(ctx, retrieved))

	updated, err := s.Store.RetrieveCategory(ctx, category.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualCategory(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteCategory(ctx, category.ID))

	_, err = s.Store.RetrieveCategory(ctx, category.ID)
	require.Error(s.T(), err)
}
