package store_test

import (
	"database/sql"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// LLM Model
//=============================================================================

// TestModelCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestModelCRUDRoundTrip() {
	ctx := s.Context()

	model := suite.NewModel()
	require.NoError(s.T(), s.Store.CreateModel(ctx, model))
	require.False(s.T(), model.ID.IsZero())

	modelID, err := s.Store.ModelExistsByName(ctx, model.Name, nil)
	require.NoError(s.T(), err)
	require.Equal(s.T(), model.ID, modelID)

	providerID := suite.ProviderID
	modelID, err = s.Store.ModelExistsByName(ctx, model.Name, &providerID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), model.ID, modelID)

	providerID = ulid.Make()
	_, err = s.Store.ModelExistsByName(ctx, model.Name, &providerID)
	require.ErrorIs(s.T(), err, sql.ErrNoRows)

	rows, err := s.Store.ListModels(ctx, filter.Where("id", filter.Eq, model.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), model.Name, rows[0].Name)
	require.Equal(s.T(), model.Slug, rows[0].Slug)

	retrieved, err := s.Store.RetrieveModel(ctx, model.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), model.Name, retrieved.Name)

	suite.UpdateModel(retrieved)
	require.NoError(s.T(), s.Store.UpdateModel(ctx, retrieved))

	updated, err := s.Store.RetrieveModel(ctx, model.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.Name, updated.Name)

	require.NoError(s.T(), s.Store.DeleteModel(ctx, model.ID))

	_, err = s.Store.RetrieveModel(ctx, model.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestModelDuplicateSlug verifies (provider_id, slug) uniqueness is enforced.
func (s *storeSuite) TestModelDuplicateSlug() {
	ctx := s.Context()

	first := suite.NewModel()
	first.Slug = "shared-model-slug"
	require.NoError(s.T(), s.Store.CreateModel(ctx, first))

	other := suite.NewProvider()
	require.NoError(s.T(), s.Store.CreateProvider(ctx, other))

	crossProvider := suite.NewModel()
	crossProvider.ProviderID = ulid.NullULID{ULID: other.ID, Valid: true}
	crossProvider.Slug = "shared-model-slug"
	require.NoError(s.T(), s.Store.CreateModel(ctx, crossProvider))

	dup := suite.NewModel()
	dup.Slug = "shared-model-slug"
	require.ErrorIs(s.T(), s.Store.CreateModel(ctx, dup), terrors.ErrAlreadyExists)

	models, err := s.Store.ListModels(ctx, filter.Where("slug", filter.Eq, "shared-model-slug"))
	require.NoError(s.T(), err)
	require.Len(s.T(), models, 2)
}
