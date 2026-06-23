package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// LLM Model
//=============================================================================

// TestModelCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestModelCRUDRoundTrip() {
	ctx := s.Context()

	model := suite.NewLLMModel()
	require.NoError(s.T(), s.Store.CreateModel(ctx, model))
	require.False(s.T(), model.ID.IsZero())

	rows, err := s.Store.ListModels(ctx, (&filter.Filter{}).Where("id", filter.Eq, model.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), model.Name, rows[0].Name)
	require.Equal(s.T(), model.Slug, rows[0].Slug)

	retrieved, err := s.Store.RetrieveModel(ctx, model.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), model.Name, retrieved.Name)

	suite.UpdateLLMModel(retrieved)
	require.NoError(s.T(), s.Store.UpdateModel(ctx, retrieved))

	updated, err := s.Store.RetrieveModel(ctx, model.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.Name, updated.Name)

	require.NoError(s.T(), s.Store.DeleteModel(ctx, model.ID))

	_, err = s.Store.RetrieveModel(ctx, model.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestModelDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestModelDuplicateSlug() {
	ctx := s.Context()

	dup := suite.NewLLMModel()
	dup.Slug = "fixture-model"
	require.ErrorIs(s.T(), s.Store.CreateModel(ctx, dup), terrors.ErrAlreadyExists)
}
