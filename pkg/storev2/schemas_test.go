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
// Schema
//=============================================================================

// TestSchemaCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestSchemaCRUDRoundTrip() {
	ctx := s.Context()

	schema := suite.NewSchema()
	require.NoError(s.T(), s.Store.CreateSchema(ctx, schema))
	require.False(s.T(), schema.ID.IsZero())

	rows, err := s.Store.ListSchemas(ctx, (&filter.Filter{}).Where("id", filter.Eq, schema.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualSchema(schema, rows[0]))

	retrieved, err := s.Store.RetrieveSchema(ctx, schema.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualSchema(schema, retrieved))

	suite.UpdateSchema(retrieved)
	require.NoError(s.T(), s.Store.UpdateSchema(ctx, retrieved))

	updated, err := s.Store.RetrieveSchema(ctx, schema.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualSchema(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteSchema(ctx, schema.ID))

	_, err = s.Store.RetrieveSchema(ctx, schema.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestSchemaDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestSchemaDuplicateSlug() {
	ctx := s.Context()

	first := suite.NewSchema()
	require.NoError(s.T(), s.Store.CreateSchema(ctx, first))

	dup := suite.NewSchema()
	dup.Slug = first.Slug
	require.ErrorIs(s.T(), s.Store.CreateSchema(ctx, dup), terrors.ErrAlreadyExists)
}

// TestSchemaDeleteRestricted verifies a schema referenced by an experiment cannot be deleted.
func (s *storeSuite) TestSchemaDeleteRestricted() {
	ctx := s.Context()

	schema := suite.NewSchema()
	require.NoError(s.T(), s.Store.CreateSchema(ctx, schema))

	experiment := suite.NewExperiment()
	experiment.InputSchemaID = ulid.NullULID{ULID: schema.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateExperiment(ctx, experiment))

	require.ErrorIs(s.T(), s.Store.DeleteSchema(ctx, schema.ID), terrors.ErrDeleteRestricted)
}
