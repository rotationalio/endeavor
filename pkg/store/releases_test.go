package store_test

import (
	"database/sql"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/store/suite/testdata"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

//=============================================================================
// Release
//=============================================================================

// TestReleaseCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestReleaseCRUDRoundTrip() {
	ctx := s.Context()

	release := suite.NewRelease()
	release.Version = semver.MustParse("2.0.0")
	require.NoError(s.T(), s.Store.CreateRelease(ctx, release))
	require.False(s.T(), release.ID.IsZero())

	rows, err := s.Store.ListReleases(ctx, filter.Where("id", filter.Eq, release.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), release.Version.String(), rows[0].Version.String())

	retrieved, err := s.Store.RetrieveRelease(ctx, release.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), release.Version.String(), retrieved.Version.String())

	suite.UpdateRelease(retrieved)
	require.NoError(s.T(), s.Store.UpdateRelease(ctx, retrieved))

	updated, err := s.Store.RetrieveRelease(ctx, release.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.UsageID, updated.UsageID)

	require.NoError(s.T(), s.Store.DeleteRelease(ctx, release.ID))

	_, err = s.Store.RetrieveRelease(ctx, release.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestReleaseMissingTask verifies create rejects a missing task reference.
func (s *storeSuite) TestReleaseMissingTask() {
	release := suite.NewRelease()
	release.TaskID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateRelease(s.Context(), release), errors.ErrMissingReference)
}

// TestReleaseDeleteCascadesGenerations verifies deleting a release also deletes
// generations owned by that release.
func (s *storeSuite) TestReleaseDeleteCascadesGenerations() {
	ctx := s.Context()

	s.applyTestFixture("release_delete_restricted.sql")
	require.NoError(s.T(), s.Store.DeleteRelease(ctx, suite.ReleaseID))
	_, err := s.Store.RetrieveGeneration(ctx, testdata.ReleaseDeleteRestrictedGenerationID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestReleaseCloneChangesEnvironment verifies cloning creates a new Release in
// the requested environment while preserving the source task and version and
// resetting deployment state.
func (s *storeSuite) TestReleaseCloneChangesEnvironment() {
	ctx := s.Context()
	source := suite.NewRelease()
	require.NoError(s.T(), s.Store.CreateRelease(ctx, source))

	environment := suite.NewEnvironment()
	environment.Slug = "clone-environment"
	require.NoError(s.T(), s.Store.CreateEnvironment(ctx, environment))

	clone, err := s.Store.CloneRelease(ctx, source, environment.ID)
	require.NoError(s.T(), err)
	require.NotEqual(s.T(), source.ID, clone.ID)
	require.Equal(s.T(), environment.ID, clone.EnvironmentID)
	require.Equal(s.T(), source.TaskID, clone.TaskID)
	require.Equal(s.T(), source.Version, clone.Version)
	require.False(s.T(), clone.IsRetired())
	require.False(s.T(), clone.DeployedOn.Valid)
}

// TestLatestReleaseUsesHighestActiveSemanticVersion verifies LatestRelease
// selects the highest semantic version among deployed, non-retired Releases
// and ignores retired Releases.
func (s *storeSuite) TestLatestReleaseUsesHighestActiveSemanticVersion() {
	ctx := s.Context()
	for _, version := range []string{"1.9.0", "1.10.0", "2.0.0"} {
		release := suite.NewRelease()
		release.Version = semver.MustParse(version)
		release.EnvironmentID = suite.EnvironmentID
		release.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}
		if version == "2.0.0" {
			release.RetiredOn = sql.NullTime{Time: time.Now(), Valid: true}
		}
		require.NoError(s.T(), s.Store.CreateRelease(ctx, release))
	}

	latest, err := s.Store.LatestRelease(ctx, suite.TaskID, suite.EnvironmentID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), "1.10.0", latest.Version.String())
	require.True(s.T(), latest.IsDeployed())
	require.False(s.T(), latest.IsRetired())
}

// TestReleaseSnapshotsExperimentCapabilities verifies promotion copies every
// prompt, resource, tool, and derived integration associated with an Experiment
// and that cloning reproduces exactly the same association IDs.
func (s *storeSuite) TestReleaseSnapshotsExperimentCapabilities() {
	ctx := s.Context()
	experiment := suite.NewExperiment()
	experiment.TaskID = suite.TaskID
	experiment.ModelID = ulid.NullULID{ULID: suite.ModelID, Valid: true}
	require.NoError(s.T(), s.Store.CreateExperiment(ctx, experiment))
	require.NoError(s.T(), s.Store.CreateExperimentPrompt(ctx, &models.ExperimentPrompt{
		ExperimentID: experiment.ID,
		PromptID:     suite.MCPPromptID,
	}))
	require.NoError(s.T(), s.Store.CreateExperimentResource(ctx, &models.ExperimentResource{
		ExperimentID: experiment.ID,
		ResourceID:   suite.MCPResourceID,
	}))
	require.NoError(s.T(), s.Store.CreateExperimentTool(ctx, &models.ExperimentTool{
		ExperimentID: experiment.ID,
		ToolID:       suite.MCPToolID,
	}))

	additionalIntegration := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, additionalIntegration))
	additionalPrompt := suite.NewMCPPrompt()
	additionalPrompt.IntegrationID = additionalIntegration.ID
	require.NoError(s.T(), s.Store.CreateMCPPrompt(ctx, additionalPrompt))
	require.NoError(s.T(), s.Store.CreateExperimentPrompt(ctx, &models.ExperimentPrompt{
		ExperimentID: experiment.ID,
		PromptID:     additionalPrompt.ID,
	}))

	release := suite.NewRelease()
	release.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateRelease(ctx, release))
	require.ErrorIs(s.T(), s.Store.DeleteIntegration(ctx, suite.IntegrationID), errors.ErrDeleteRestricted)

	listReleaseAssociationIDs := func(table, column string, releaseID ulid.ULID) (ids []ulid.ULID, err error) {
		err = s.Store.WithReadOnly(ctx, func(tx *store.Txn) error {
			rows, err := tx.Query(
				"SELECT "+column+" FROM "+table+" WHERE release_id=:release_id",
				sql.Named("release_id", releaseID),
			)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id ulid.ULID
				if err := rows.Scan(&id); err != nil {
					return err
				}
				ids = append(ids, id)
			}
			return rows.Err()
		})
		return ids, err
	}

	expectedAssociations := []struct {
		table  string
		column string
		ids    []ulid.ULID
	}{
		{"release_integrations", "integration_id", []ulid.ULID{suite.IntegrationID, additionalIntegration.ID}},
		{"release_prompts", "prompt_id", []ulid.ULID{suite.MCPPromptID, additionalPrompt.ID}},
		{"release_resources", "resource_id", []ulid.ULID{suite.MCPResourceID}},
		{"release_tools", "tool_id", []ulid.ULID{suite.MCPToolID}},
	}
	for _, association := range expectedAssociations {
		ids, err := listReleaseAssociationIDs(association.table, association.column, release.ID)
		require.NoError(s.T(), err)
		require.ElementsMatch(s.T(), association.ids, ids)
	}

	environment := suite.NewEnvironment()
	environment.Slug = "capability-clone-environment"
	require.NoError(s.T(), s.Store.CreateEnvironment(ctx, environment))
	clone, err := s.Store.CloneRelease(ctx, release, environment.ID)
	require.NoError(s.T(), err)
	for _, association := range expectedAssociations {
		ids, err := listReleaseAssociationIDs(association.table, association.column, clone.ID)
		require.NoError(s.T(), err)
		require.ElementsMatch(s.T(), association.ids, ids)
	}
}

// TestReleaseUpdatePreservesIdentity verifies update changes mutable fields but
// leaves the Release identity and environment unchanged.
func (s *storeSuite) TestReleaseUpdatePreservesIdentity() {
	ctx := s.Context()
	t := s.T()

	release := suite.NewRelease()
	require.NoError(t, s.Store.CreateRelease(ctx, release))

	row, err := s.Store.RetrieveRelease(ctx, release.ID)
	require.NoError(t, err)

	row.RetiredOn.Valid = true
	row.RetiredOn.Time = time.Now()
	require.NoError(t, s.Store.UpdateRelease(ctx, row))

	updated, err := s.Store.RetrieveRelease(ctx, release.ID)
	require.NoError(t, err)
	require.Equal(t, release.ID, updated.ID)
	require.Equal(t, suite.EnvironmentID, updated.EnvironmentID)
	require.True(t, updated.IsRetired())
}

func experimentDeployState(s *storeSuite, experimentID ulid.ULID) models.ExperimentDeployState {
	s.T().Helper()
	var state models.ExperimentDeployState
	require.NoError(s.T(), s.Store.WithReadOnly(s.Context(), func(tx *store.Txn) (err error) {
		state, err = tx.ExperimentDeployState(experimentID)
		return err
	}))
	return state
}

// TestExperimentDeployState verifies live releases take precedence, otherwise
// the most recently retired release is selected for re-deployment.
func (s *storeSuite) TestExperimentDeployState() {
	ctx := s.Context()
	t := s.T()

	experiment := suite.NewExperiment()
	experiment.Name = "Deploy State Experiment"
	experiment.Slug = "deploy-state-experiment"
	require.NoError(t, s.Store.CreateExperiment(ctx, experiment))

	state := experimentDeployState(s, experiment.ID)
	require.False(t, state.Live)
	require.True(t, state.RedeployReleaseID.IsZero())

	older := suite.NewRelease()
	older.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	older.DeployedOn = sql.NullTime{Time: time.Now().Add(-2 * time.Hour), Valid: true}
	older.RetiredOn = sql.NullTime{Time: time.Now().Add(-time.Hour), Valid: true}
	require.NoError(t, s.Store.CreateRelease(ctx, older))

	newer := suite.NewRelease()
	newer.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	newer.DeployedOn = sql.NullTime{Time: time.Now().Add(-30 * time.Minute), Valid: true}
	newer.RetiredOn = sql.NullTime{Time: time.Now().Add(-time.Minute), Valid: true}
	require.NoError(t, s.Store.CreateRelease(ctx, newer))

	state = experimentDeployState(s, experiment.ID)
	require.False(t, state.Live)
	require.True(t, state.LiveReleaseID.IsZero())
	require.Equal(t, newer.ID, state.RedeployReleaseID)

	live := suite.NewRelease()
	live.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	live.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}
	require.NoError(t, s.Store.CreateRelease(ctx, live))

	state = experimentDeployState(s, experiment.ID)
	require.True(t, state.Live)
	require.Equal(t, live.ID, state.LiveReleaseID)
	require.True(t, state.RedeployReleaseID.IsZero())
}

func nextTaskReleaseVersion(s *storeSuite, taskID ulid.ULID) semver.Version {
	s.T().Helper()
	var version semver.Version
	require.NoError(s.T(), s.Store.WithReadOnly(s.Context(), func(tx *store.Txn) (err error) {
		version, err = tx.NextTaskReleaseVersion(taskID)
		return err
	}))
	return version
}

// TestNextTaskReleaseVersion verifies the deploy modal suggestion uses the
// highest semantic version on the task regardless of live or retired state.
func (s *storeSuite) TestNextTaskReleaseVersion() {
	ctx := s.Context()
	t := s.T()

	task := suite.NewTask()
	task.Name = "Next Version Task"
	task.Slug = "next-version-task"
	require.NoError(t, s.Store.CreateTask(ctx, task))

	require.Equal(t, "1.0.0", nextTaskReleaseVersion(s, task.ID).String())

	experiment := suite.NewExperiment()
	experiment.TaskID = task.ID
	experiment.Name = "Next Version Experiment"
	experiment.Slug = "next-version-experiment"
	require.NoError(t, s.Store.CreateExperiment(ctx, experiment))

	retired := suite.NewRelease()
	retired.TaskID = task.ID
	retired.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	retired.Version = semver.MustParse("1.10.0")
	retired.DeployedOn = sql.NullTime{Time: time.Now().Add(-time.Hour), Valid: true}
	retired.RetiredOn = sql.NullTime{Time: time.Now().Add(-time.Minute), Valid: true}
	require.NoError(t, s.Store.CreateRelease(ctx, retired))

	live := suite.NewRelease()
	live.TaskID = task.ID
	live.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	live.Version = semver.MustParse("1.9.0")
	live.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}
	require.NoError(t, s.Store.CreateRelease(ctx, live))

	require.Equal(t, "1.11.0", nextTaskReleaseVersion(s, task.ID).String())
}

func (s *storeSuite) TestListModelReleases() {
	ctx := s.Context()
	t := s.T()

	model := suite.NewModel()
	require.NoError(t, s.Store.CreateModel(ctx, model))

	// Create environments for the model
	environments := make([]*models.Environment, 0, 3)
	for range 3 {
		environment := suite.NewEnvironment()
		require.NoError(t, s.Store.CreateEnvironment(ctx, environment))
		environments = append(environments, environment)
	}

	// Create experiments for the model
	experiments := make([]*models.Experiment, 0, 3)
	for range 3 {
		experiment := suite.NewExperiment()
		experiment.ModelID = ulid.NullULID{ULID: model.ID, Valid: true}
		require.NoError(t, s.Store.CreateExperiment(ctx, experiment))
		experiments = append(experiments, experiment)
	}

	// Create releases
	release := suite.NewRelease()
	release.ExperimentID = ulid.NullULID{ULID: experiments[0].ID, Valid: true}
	release.EnvironmentID = environments[0].ID
	require.NoError(t, s.Store.CreateRelease(ctx, release))
	release = suite.NewRelease()
	release.ExperimentID = ulid.NullULID{ULID: experiments[1].ID, Valid: true}
	release.EnvironmentID = environments[1].ID
	require.NoError(t, s.Store.CreateRelease(ctx, release))

	releases, err := s.Store.ListModelReleases(ctx, model.ID, filter.New())
	require.NoError(t, err)
	require.Len(t, releases, 2)
	require.Equal(t, releases[0].ExperimentID.ULID, experiments[0].ID)
	require.Equal(t, releases[0].EnvironmentID, environments[0].ID)
	require.Equal(t, releases[1].ExperimentID.ULID, experiments[1].ID)
	require.Equal(t, releases[1].EnvironmentID, environments[1].ID)
}
