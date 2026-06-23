package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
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
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestCategoryDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestCategoryDuplicateSlug() {
	ctx := s.Context()

	dup := suite.NewCategory()
	dup.Slug = "fixture-category"
	require.ErrorIs(s.T(), s.Store.CreateCategory(ctx, dup), terrors.ErrAlreadyExists)
}

// TestCategoryUnenforcedParentID verifies parent_id is not FK-enforced at the database.
func (s *storeSuite) TestCategoryUnenforcedParentID() {
	category := suite.NewCategory()
	category.ParentID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
	require.NoError(s.T(), s.Store.CreateCategory(s.Context(), category))
}
