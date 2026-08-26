package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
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

	rows, err := s.Store.ListEnvironments(ctx, filter.Where("id", filter.Eq, environment.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), environment.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), environment.Equal(retrieved))

	suite.UpdateEnvironment(retrieved)
	require.NoError(s.T(), s.Store.UpdateEnvironment(ctx, retrieved))

	updated, err := s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteEnvironment(ctx, environment.ID))

	_, err = s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestDefaultEnvironmentPromotion verifies that promoting one environment clears
// the previous global default.
func (s *storeSuite) TestDefaultEnvironmentPromotion() {
	ctx := s.Context()

	original, err := s.Store.RetrieveDefaultEnvironment(ctx)
	require.NoError(s.T(), err)
	require.True(s.T(), original.IsDefault)

	promoted := suite.NewEnvironment()
	require.NoError(s.T(), s.Store.CreateEnvironment(ctx, promoted))
	require.NoError(s.T(), s.Store.SetDefaultEnvironment(ctx, promoted.ID))

	updatedOriginal, err := s.Store.RetrieveEnvironment(ctx, original.ID)
	require.NoError(s.T(), err)
	require.False(s.T(), updatedOriginal.IsDefault)

	updatedPromoted, err := s.Store.RetrieveDefaultEnvironment(ctx)
	require.NoError(s.T(), err)
	require.Equal(s.T(), promoted.ID, updatedPromoted.ID)
	require.True(s.T(), updatedPromoted.IsDefault)
}

// TestEnvironmentMissingProvider verifies create rejects a missing provider reference.
func (s *storeSuite) TestEnvironmentMissingProvider() {
	env := suite.NewEnvironment()
	env.ProviderID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
	require.ErrorIs(s.T(), s.Store.CreateEnvironment(s.Context(), env), terrors.ErrMissingReference)
}

// TestEnvironmentDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestEnvironmentDuplicateSlug() {
	ctx := s.Context()
	require := s.Require()

	dup := suite.NewEnvironment()
	dup.Slug = "fixture-environment"

	require.NoError(s.Store.CreateEnvironment(ctx, dup))
	require.NotEqual("fixture-environment", dup.Slug)
	require.Regexp("^fixture-environment-[a-zA-Z]{4}$", dup.Slug)
}

// TestEnvironmentDeleteRestricted verifies an environment cannot be deleted
// while a Release is deployed to it.
func (s *storeSuite) TestEnvironmentDeleteRestricted() {
	require.ErrorIs(s.T(), s.Store.DeleteEnvironment(s.Context(), suite.EnvironmentID), terrors.ErrDeleteRestricted)

	_, err := s.Store.RetrieveEnvironment(s.Context(), suite.EnvironmentID)
	require.NoError(s.T(), err)
	_, err = s.Store.RetrieveRelease(s.Context(), suite.ReleaseID)
	require.NoError(s.T(), err)
}

// TestEnsureEnvironmentOnOpen verifies the initialization path used by store.Open
// creates the default production environment when the environments table is empty.
func (s *storeSuite) TestEnsureEnvironmentOnOpen() {
	ctx := s.Context()

	s.deleteAllEnvironments()
	require.NoError(s.T(), s.Store.Initialize())

	environments, err := s.Store.ListEnvironments(ctx, nil)
	require.NoError(s.T(), err)
	s.requireDefaultProductionEnvironment(environments)
}

// TestEnsureEnvironmentAfterDeleteLast verifies DeleteEnvironment recreates the
// default production environment when the last environment is removed.
func (s *storeSuite) TestEnsureEnvironmentAfterDeleteLast() {
	ctx := s.Context()

	// Releases protect their environment from deletion.
	require.NoError(s.T(), s.Store.DeleteRelease(ctx, suite.ReleaseID))
	require.NoError(s.T(), s.Store.DeleteEnvironment(ctx, suite.EnvironmentID))

	_, err := s.Store.RetrieveEnvironment(ctx, suite.EnvironmentID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)

	environments, err := s.Store.ListEnvironments(ctx, nil)
	require.NoError(s.T(), err)
	s.requireDefaultProductionEnvironment(environments)
}

// Test listing environments for a model.
func (s *storeSuite) TestListModelEnvironments() {
	ctx := s.Context()

	model := suite.NewModel()
	require.NoError(s.T(), s.Store.CreateModel(ctx, model))

	// Create some environments.
	environments := make([]*models.Environment, 0)
	for i := 0; i < 3; i++ {
		environment := suite.NewEnvironment()
		require.NoError(s.T(), s.Store.CreateEnvironment(ctx, environment))
		environments = append(environments, environment)
	}

	// Create some experiments for the model.
	experiments := make([]*models.Experiment, 0)
	for i := 0; i < 3; i++ {
		experiment := suite.NewExperiment()
		experiment.ModelID = ulid.NullULID{ULID: model.ID, Valid: true}
		require.NoError(s.T(), s.Store.CreateExperiment(ctx, experiment))
		experiments = append(experiments, experiment)
	}

	// Create experiment releases
	release := suite.NewRelease()
	release.ExperimentID = ulid.NullULID{ULID: experiments[0].ID, Valid: true}
	release.EnvironmentID = environments[0].ID
	require.NoError(s.T(), s.Store.CreateRelease(ctx, release))
	release = suite.NewRelease()
	release.ExperimentID = ulid.NullULID{ULID: experiments[1].ID, Valid: true}
	release.EnvironmentID = environments[1].ID
	require.NoError(s.T(), s.Store.CreateRelease(ctx, release))

	modelEnvironments, err := s.Store.ListModelEnvironments(ctx, model.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), modelEnvironments, 2)
	require.Equal(s.T(), environments[0].ID, modelEnvironments[0].ID)
	require.Equal(s.T(), environments[1].ID, modelEnvironments[1].ID)
}

func (s *storeSuite) deleteAllEnvironments() {
	s.T().Helper()
	_, err := s.DB.ExecContext(s.Context(), "DELETE FROM releases")
	require.NoError(s.T(), err)
	_, err = s.DB.ExecContext(s.Context(), "DELETE FROM environments")
	require.NoError(s.T(), err)
}

func (s *storeSuite) requireDefaultProductionEnvironment(environments []*models.Environment) {
	s.T().Helper()
	require.Len(s.T(), environments, 1)
	require.Equal(s.T(), "Production", environments[0].Name)
	require.Equal(s.T(), "production", environments[0].Slug)
	require.True(s.T(), environments[0].Description.Valid)
	require.Equal(s.T(), "Live environment to integrate agents and tasks with end user systems and data.", environments[0].Description.String)
	require.True(s.T(), environments[0].Version.Valid)
	require.Equal(s.T(), "1.0.0", environments[0].Version.String)
	require.False(s.T(), environments[0].ProviderID.Valid)
	require.True(s.T(), environments[0].IsDefault)
}
