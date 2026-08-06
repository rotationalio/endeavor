package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/store/suite/testdata"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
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

	rows, err := s.Store.ListSchemas(ctx, filter.Where("id", filter.Eq, schema.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), schema.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveSchema(ctx, schema.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), schema.Equal(retrieved))

	suite.UpdateSchema(retrieved)
	require.NoError(s.T(), s.Store.UpdateSchema(ctx, retrieved))

	updated, err := s.Store.RetrieveSchema(ctx, schema.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteSchema(ctx, schema.ID))

	_, err = s.Store.RetrieveSchema(ctx, schema.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestSchemaDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestSchemaDuplicateSlug() {
	ctx := s.Context()
	require := s.Require()

	first := suite.NewSchema()
	first.Name = "Fixture Schema"
	first.Slug = ""
	require.NoError(s.Store.CreateSchema(ctx, first))

	dup := suite.NewSchema()
	dup.Name = "Different Schema Name"
	dup.Slug = first.Slug
	require.NoError(s.Store.CreateSchema(ctx, dup))
	require.NotEqual(first.Slug, dup.Slug)
	require.Regexp("^fixture-schema-[a-zA-Z]{4}$", dup.Slug)
}

// TestSchemaSlugUniqueness verifies missing slugs are generated uniquely for duplicate names.
func (s *storeSuite) TestSchemaSlugUniqueness() {
	ctx := s.Context()

	first := suite.NewSchema()
	first.Slug = ""
	require.NoError(s.T(), s.Store.CreateSchema(ctx, first))
	require.NotEmpty(s.T(), first.Slug)

	second := suite.NewSchema()
	second.Slug = ""
	require.NoError(s.T(), s.Store.CreateSchema(ctx, second))
	require.NotEmpty(s.T(), second.Slug)
	require.NotEqual(s.T(), first.Slug, second.Slug)
}

// TestSchemaDeleteRestricted verifies a schema referenced by an experiment cannot be deleted.
func (s *storeSuite) TestSchemaDeleteRestricted() {
	ctx := s.Context()

	s.applyTestFixture("schema_delete_restricted.sql")
	require.ErrorIs(s.T(), s.Store.DeleteSchema(ctx, testdata.SchemaDeleteRestrictedID), terrors.ErrDeleteRestricted)
}
