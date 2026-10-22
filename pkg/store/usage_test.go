package store_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/stats"
)

//=============================================================================
// Usage
//=============================================================================

// TestUsageCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestUsageCRUDRoundTrip() {
	ctx := s.Context()

	usage := suite.NewUsage()
	require.NoError(s.T(), s.Store.CreateUsage(ctx, usage))
	require.False(s.T(), usage.ID.IsZero())

	rows, err := s.Store.ListUsages(ctx, filter.Where("id", filter.Eq, usage.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), usage.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), usage.Equal(retrieved))

	suite.UpdateUsage(retrieved)
	require.NoError(s.T(), s.Store.UpdateUsage(ctx, retrieved))

	updated, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteUsage(ctx, usage.ID))

	_, err = s.Store.RetrieveUsage(ctx, usage.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestRecordToolUsage verifies integration usage recording for both fresh and
// existing usage rows.
func (s *storeSuite) TestRecordToolUsage() {
	ctx := s.Context()

	for _, test := range []struct {
		name     string
		existing bool
	}{
		{name: "fresh usage row"},
		{name: "existing usage row", existing: true},
	} {
		s.T().Run(test.name, func(t *testing.T) {
			integration := suite.NewIntegration()
			baseline := &models.Usage{}

			if test.existing {
				usage := suite.NewUsage()
				require.NoError(t, s.Store.CreateUsage(ctx, usage))
				integration.UsageID = ulid.NullULID{ULID: usage.ID, Valid: true}
				baseline = usage
			}

			require.NoError(t, s.Store.CreateIntegration(ctx, integration))

			delta := suite.NewUsage()
			require.NoError(t, s.Store.RecordToolUsage(ctx, integration.ID, delta))

			recordedIntegration, err := s.Store.RetrieveIntegration(ctx, integration.ID)
			require.NoError(t, err)
			require.True(t, recordedIntegration.UsageID.Valid)
			if test.existing {
				require.Equal(t, integration.UsageID.ULID, recordedIntegration.UsageID.ULID)
			}

			recordedUsage := mustRetrieveUsage(t, s, ctx, recordedIntegration.UsageID.ULID)
			assertUsageMerge(t, baseline, recordedUsage, delta)
		})
	}
}

// TestRecordUsageDelta verifies usage-only aggregation without a generation parent.
func (s *storeSuite) TestRecordUsageDelta() {
	ctx := s.Context()
	provider := suite.NewProvider()
	require.NoError(s.T(), s.Store.CreateProvider(ctx, provider))

	model := suite.NewModel()
	model.ProviderID = ulid.NullULID{ULID: provider.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateModel(ctx, model))

	globalBaseline := &models.Usage{}
	if global, err := s.Store.RetrieveUsage(ctx, config.GlobalUsageMetricsID); err == nil {
		globalBaseline = global
	} else {
		require.ErrorIs(s.T(), err, tidal.ErrNotFound)
	}
	providerBaseline := &models.Usage{}
	modelBaseline := &models.Usage{}
	delta := generationUsageDelta()

	require.NoError(s.T(), s.Store.RecordUsageDelta(ctx, delta, provider.ID.String(), model.ID.String()))

	recordedProvider, err := s.Store.RetrieveProvider(ctx, provider.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), recordedProvider.UsageID.Valid)
	recordedModel, err := s.Store.RetrieveModel(ctx, model.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), recordedModel.UsageID.Valid)
	recordedGlobal := mustRetrieveUsage(s.T(), s, ctx, config.GlobalUsageMetricsID)

	assertUsageMerge(s.T(), globalBaseline, recordedGlobal, delta)
	assertUsageMerge(s.T(), providerBaseline, mustRetrieveUsage(s.T(), s, ctx, recordedProvider.UsageID.ULID), delta)
	assertUsageMerge(s.T(), modelBaseline, mustRetrieveUsage(s.T(), s, ctx, recordedModel.UsageID.ULID), delta)
}

// TestRecordUsage verifies usage aggregation for fresh and existing rows. It
// confirms experiment generations aggregate through experiment, task, and
// agent, while Release generations aggregate through Release, task, and agent
// without updating the Release's originating Experiment.
func (s *storeSuite) TestRecordUsage() {
	ctx := s.Context()

	for _, test := range []struct {
		name       string
		experiment bool
		existing   bool
	}{
		{name: "release fresh", existing: false},
		{name: "release existing", existing: true},
		{name: "experiment fresh", experiment: true, existing: false},
		{name: "experiment existing", experiment: true, existing: true},
	} {
		s.T().Run(test.name, func(t *testing.T) {
			// Capture the global aggregate before recording so both newly
			// created and previously existing global rows can be compared.
			globalBefore, globalErr := s.Store.RetrieveUsage(ctx, config.GlobalUsageMetricsID)
			if globalErr != nil {
				require.ErrorIs(t, globalErr, tidal.ErrNotFound)
			}
			globalBaseline := &models.Usage{}
			if globalBefore != nil {
				globalBaseline = globalBefore
			}

			// Build the shared parent tree: agent -> task, with either a task
			// version or an experiment selected as the generation's direct parent.
			agent := suite.NewAgent()
			task := suite.NewTask()
			task.AgentID = agent.ID

			// For existing-row cases, create and attach usage rows up front.
			// Fresh-row cases leave every usage_id null so RecordUsage must create
			// and attach zeroed usage rows.
			var agentUsage, taskUsage, parentUsage, providerUsage, modelUsage *models.Usage
			if test.existing {
				agentUsage = suite.NewUsage()
				taskUsage = suite.NewUsage()
				parentUsage = suite.NewUsage()
				providerUsage = suite.NewUsage()
				modelUsage = suite.NewUsage()
				require.NoError(t, s.Store.CreateUsage(ctx, agentUsage))
				require.NoError(t, s.Store.CreateUsage(ctx, taskUsage))
				require.NoError(t, s.Store.CreateUsage(ctx, parentUsage))
				require.NoError(t, s.Store.CreateUsage(ctx, providerUsage))
				require.NoError(t, s.Store.CreateUsage(ctx, modelUsage))
				agent.UsageID = ulid.NullULID{ULID: agentUsage.ID, Valid: true}
				task.UsageID = ulid.NullULID{ULID: taskUsage.ID, Valid: true}
			}

			// Keep the expected pre-recording usage state in the same order as
			// the usage rows checked below.
			baselineUsages := []*models.Usage{
				agentUsage, taskUsage, providerUsage, modelUsage, parentUsage,
			}
			experimentBaseline := &models.Usage{}
			for i, baseline := range baselineUsages {
				if baseline == nil {
					baselineUsages[i] = &models.Usage{}
				}
			}
			baselineUsages = append(baselineUsages, globalBaseline)

			// Persist the agent and task before creating resources that reference
			// them, then create the provider/model association used by the test.
			require.NoError(t, s.Store.CreateAgent(ctx, agent))
			task.AgentID = agent.ID
			require.NoError(t, s.Store.CreateTask(ctx, task))

			provider := suite.NewProvider()
			if test.existing {
				provider.UsageID = ulid.NullULID{ULID: providerUsage.ID, Valid: true}
			}
			require.NoError(t, s.Store.CreateProvider(ctx, provider))

			model := suite.NewModel()
			model.ProviderID = ulid.NullULID{ULID: provider.ID, Valid: true}
			if test.existing {
				model.UsageID = ulid.NullULID{ULID: modelUsage.ID, Valid: true}
			}
			require.NoError(t, s.Store.CreateModel(ctx, model))

			// Create either an experiment-backed or release-backed generation
			// and record its usage through the public Store API.
			generation := suite.NewGeneration()
			if test.experiment {
				// The experiment path records experiment, task, agent, provider,
				// model, and global usage.
				experiment := suite.NewExperiment()
				experiment.TaskID = task.ID
				experiment.ModelID = ulid.NullULID{ULID: model.ID, Valid: true}
				if test.existing {
					experiment.UsageID = ulid.NullULID{ULID: parentUsage.ID, Valid: true}
				}
				require.NoError(t, s.Store.CreateExperiment(ctx, experiment))
				generation.ReleaseID = ulid.NullULID{}
				generation.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}

				require.NoError(t, s.Store.RecordUsage(ctx, generation, provider.ID.String(), model.ID.String()))

				recordedExperiment, retrieveErr := s.Store.RetrieveExperiment(ctx, sql.Named("id", experiment.ID))
				require.NoError(t, retrieveErr)
				require.True(t, recordedExperiment.UsageID.Valid)
				parentUsage = mustRetrieveUsage(t, s, ctx, recordedExperiment.UsageID.ULID)
			} else {
				// The release path records release, task, agent,
				// provider, model, and global usage, but not the
				// experiment from which the release originated.
				experiment := suite.NewExperiment()
				experiment.TaskID = task.ID
				experiment.ModelID = ulid.NullULID{ULID: model.ID, Valid: true}
				if test.existing {
					experimentUsage := suite.NewUsage()
					require.NoError(t, s.Store.CreateUsage(ctx, experimentUsage))
					experiment.UsageID = ulid.NullULID{ULID: experimentUsage.ID, Valid: true}
					experimentBaseline = experimentUsage
				}
				require.NoError(t, s.Store.CreateExperiment(ctx, experiment))

				release := suite.NewRelease()
				release.TaskID = task.ID
				release.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
				if test.existing {
					release.UsageID = ulid.NullULID{ULID: parentUsage.ID, Valid: true}
				}
				require.NoError(t, s.Store.CreateRelease(ctx, release))
				generation.ReleaseID = ulid.NullULID{ULID: release.ID, Valid: true}
				generation.ExperimentID = ulid.NullULID{}

				require.NoError(t, s.Store.RecordUsage(ctx, generation, provider.ID.String(), model.ID.String()))

				recordedRelease, retrieveErr := s.Store.RetrieveRelease(ctx, release.ID)
				require.NoError(t, retrieveErr)
				require.True(t, recordedRelease.UsageID.Valid)
				parentUsage = mustRetrieveUsage(t, s, ctx, recordedRelease.UsageID.ULID)

				recordedExperiment, retrieveErr := s.Store.RetrieveExperiment(ctx, sql.Named("id", experiment.ID))
				require.NoError(t, retrieveErr)
				if test.existing {
					require.True(t, recordedExperiment.UsageID.Valid)
					require.True(t, experimentBaseline.Equal(mustRetrieveUsage(t, s, ctx, recordedExperiment.UsageID.ULID)))
				} else {
					require.False(t, recordedExperiment.UsageID.Valid)
				}
			}

			// Retrieve every resource in the parent tree and its attached usage
			// row so the test verifies both ID attachment and aggregation.
			recordedTask, retrieveErr := s.Store.RetrieveTask(ctx, sql.Named("id", task.ID))
			require.NoError(t, retrieveErr)
			require.True(t, recordedTask.UsageID.Valid)
			recordedTaskUsage := mustRetrieveUsage(t, s, ctx, recordedTask.UsageID.ULID)

			recordedAgent, retrieveErr := s.Store.RetrieveAgent(ctx, sql.Named("id", agent.ID))
			require.NoError(t, retrieveErr)
			require.True(t, recordedAgent.UsageID.Valid)
			recordedAgentUsage := mustRetrieveUsage(t, s, ctx, recordedAgent.UsageID.ULID)

			recordedProvider, retrieveErr := s.Store.RetrieveProvider(ctx, sql.Named("id", provider.ID))
			require.NoError(t, retrieveErr)
			require.True(t, recordedProvider.UsageID.Valid)
			recordedProviderUsage := mustRetrieveUsage(t, s, ctx, recordedProvider.UsageID.ULID)

			recordedModel, retrieveErr := s.Store.RetrieveModel(ctx, sql.Named("id", model.ID))
			require.NoError(t, retrieveErr)
			require.True(t, recordedModel.UsageID.Valid)
			recordedModelUsage := mustRetrieveUsage(t, s, ctx, recordedModel.UsageID.ULID)

			recordedGlobalUsage, retrieveErr := s.Store.RetrieveUsage(ctx, config.GlobalUsageMetricsID)
			require.NoError(t, retrieveErr)

			// Compare every usage field and every statistics property against the
			// expected merge result for all resource and global aggregates.
			recordedUsages := []*models.Usage{
				recordedAgentUsage, recordedTaskUsage, recordedProviderUsage,
				recordedModelUsage, parentUsage, recordedGlobalUsage,
			}
			delta := generationUsageDelta()
			for i, usage := range recordedUsages {
				assertUsageMerge(t, baselineUsages[i], usage, delta)
			}

			// A generation without exactly one direct parent is invalid and must
			// fail before any usage collection or aggregation occurs.
			err := s.Store.RecordUsage(ctx, &models.Generation{}, "", "")
			require.ErrorIs(t, err, errors.ErrGenerationParent)
		})
	}
}

// mustRetrieveUsage retrieves a usage row and fails the test on error.
func mustRetrieveUsage(t *testing.T, s *storeSuite, ctx context.Context, id ulid.ULID) *models.Usage {
	t.Helper()
	usage, err := s.Store.RetrieveUsage(ctx, id)
	require.NoError(t, err)
	return usage
}

// generationUsageDelta returns the expected usage represented by NewGeneration.
func generationUsageDelta() *models.Usage {
	delta := &models.Usage{Invocations: 4, Errors: 1}
	delta.Latency.Update(100 * time.Nanosecond)
	delta.InputTokens.Update(10)
	delta.OutputTokens.Update(20)
	delta.TotalTokens.Update(30)
	delta.APICost.Update(0.01)
	delta.EnergyCost.Update(0.02)
	return delta
}

// assertUsageMerge verifies scalar fields, timestamps, and all aggregate
// statistics after applying delta to before.
func assertUsageMerge(t *testing.T, before, actual, delta *models.Usage) {
	t.Helper()
	require.False(t, actual.ID.IsZero())
	require.False(t, actual.Created.IsZero())
	require.False(t, actual.Modified.IsZero())
	require.Equal(t, before.Invocations+delta.Invocations, actual.Invocations)
	require.Equal(t, before.Errors+delta.Errors, actual.Errors)
	assertStatistics(t, before.Latency, actual.Latency, delta.Latency)
	assertStatistics(t, before.InputTokens, actual.InputTokens, delta.InputTokens)
	assertStatistics(t, before.OutputTokens, actual.OutputTokens, delta.OutputTokens)
	assertStatistics(t, before.TotalTokens, actual.TotalTokens, delta.TotalTokens)
	assertStatistics(t, before.APICost, actual.APICost, delta.APICost)
	assertStatistics(t, before.EnergyCost, actual.EnergyCost, delta.EnergyCost)
}

// assertStatistics verifies every exposed property of a merged statistic.
func assertStatistics[T stats.Number](t *testing.T, before, actual, delta stats.Statistics[T]) {
	t.Helper()
	expected := before
	expected.Append(&delta)
	require.Equal(t, expected.N(), actual.N())
	require.Equal(t, expected.Minimum(), actual.Minimum())
	require.Equal(t, expected.Maximum(), actual.Maximum())
	require.Equal(t, expected.Range(), actual.Range())
	require.Equal(t, expected.Total(), actual.Total())
	require.InDelta(t, expected.Mean(), actual.Mean(), 1e-12)
	require.InDelta(t, expected.Variance(), actual.Variance(), 1e-12)
	require.InDelta(t, expected.StdDev(), actual.StdDev(), 1e-12)
}
