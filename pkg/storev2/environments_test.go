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
// Environment
//=============================================================================

// TestEnvironmentCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestEnvironmentCRUDRoundTrip() {
	ctx := s.Context()

	environment := suite.NewEnvironment()
	require.NoError(s.T(), s.Store.CreateEnvironment(ctx, environment))
	require.False(s.T(), environment.ID.IsZero())

	rows, err := s.Store.ListEnvironments(ctx, (&filter.Filter{}).Where("id", filter.Eq, environment.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualEnvironment(environment, rows[0]))

	retrieved, err := s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualEnvironment(environment, retrieved))

	suite.UpdateEnvironment(retrieved)
	require.NoError(s.T(), s.Store.UpdateEnvironment(ctx, retrieved))

	updated, err := s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualEnvironment(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteEnvironment(ctx, environment.ID))

	_, err = s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestEnvironmentMissingProvider verifies create rejects a missing provider reference.
func (s *storeSuite) TestEnvironmentMissingProvider() {
	env := suite.NewEnvironment()
	env.ProviderID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateEnvironment(s.Context(), env), terrors.ErrMissingReference)
}

// TestEnvironmentDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestEnvironmentDuplicateSlug() {
	ctx := s.Context()

	dup := suite.NewEnvironment()
	dup.Slug = "fixture-environment"
	require.ErrorIs(s.T(), s.Store.CreateEnvironment(ctx, dup), terrors.ErrAlreadyExists)
}

// TestEnvironmentProviderDeleteRestricted verifies the fixture provider cannot be deleted while referenced.
func (s *storeSuite) TestEnvironmentProviderDeleteRestricted() {
	require.ErrorIs(s.T(), s.Store.DeleteProvider(s.Context(), suite.ProviderID), terrors.ErrDeleteRestricted)
}
