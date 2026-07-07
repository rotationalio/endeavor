package store_test

// Tests for composite-key store helpers that wrap [tidal.CRUD]. These tests
// must be in this package to use the store suite; we cannot import the store
// suite from the crud package because it would create a circular dependency.

import (
	"errors"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Immutable composite rows (junction associations)
//=============================================================================

// TestAssociationCRUDRoundTrips verifies create, list, retrieve, and delete for each
// immutable junction model backed by [store.Composite], and that duplicate pairs are rejected.
func (s *storeSuite) TestAssociationCRUDRoundTrips() {
	ctx := s.Context()
	t := s.T()

	cases := []struct {
		name      string
		create    func() error
		list      func() (int, error)
		retrieve  func() error
		delete    func() error
		duplicate func() error
	}{
		{
			name: "TaskTestCase",
			create: func() error {
				return s.Store.CreateTaskTestCase(ctx, suite.NewTaskTestCase())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListTaskTestCases(ctx, (&filter.Filter{}).Where("task_id", filter.Eq, suite.TaskID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveTaskTestCase(ctx, suite.TaskID, suite.TestCaseID)
				return err
			},
			delete: func() error {
				return s.Store.DeleteTaskTestCase(ctx, suite.TaskID, suite.TestCaseID)
			},
			duplicate: func() error {
				return s.Store.CreateTaskTestCase(ctx, suite.NewTaskTestCase())
			},
		},
		{
			name: "TaskVersionIntegration",
			create: func() error {
				return s.Store.CreateTaskVersionIntegration(ctx, suite.NewTaskVersionIntegration())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListTaskVersionIntegrations(ctx, (&filter.Filter{}).Where("task_version_id", filter.Eq, suite.TaskVersionID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveTaskVersionIntegration(ctx, suite.TaskVersionID, suite.IntegrationID)
				return err
			},
			delete: func() error {
				return s.Store.DeleteTaskVersionIntegration(ctx, suite.TaskVersionID, suite.IntegrationID)
			},
			duplicate: func() error {
				return s.Store.CreateTaskVersionIntegration(ctx, suite.NewTaskVersionIntegration())
			},
		},
		{
			name: "ExperimentPrompt",
			create: func() error {
				return s.Store.CreateExperimentPrompt(ctx, suite.NewExperimentPrompt())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListExperimentPrompts(ctx, (&filter.Filter{}).Where("experiment_id", filter.Eq, suite.ExperimentID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveExperimentPrompt(ctx, suite.ExperimentID, suite.MCPPromptID)
				return err
			},
			delete: func() error {
				return s.Store.DeleteExperimentPrompt(ctx, suite.ExperimentID, suite.MCPPromptID)
			},
			duplicate: func() error {
				return s.Store.CreateExperimentPrompt(ctx, suite.NewExperimentPrompt())
			},
		},
		{
			name: "ExperimentResource",
			create: func() error {
				return s.Store.CreateExperimentResource(ctx, suite.NewExperimentResource())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListExperimentResources(ctx, (&filter.Filter{}).Where("experiment_id", filter.Eq, suite.ExperimentID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveExperimentResource(ctx, suite.ExperimentID, suite.MCPResourceID)
				return err
			},
			delete: func() error {
				return s.Store.DeleteExperimentResource(ctx, suite.ExperimentID, suite.MCPResourceID)
			},
			duplicate: func() error {
				return s.Store.CreateExperimentResource(ctx, suite.NewExperimentResource())
			},
		},
		{
			name: "ExperimentTool",
			create: func() error {
				return s.Store.CreateExperimentTool(ctx, suite.NewExperimentTool())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListExperimentTools(ctx, (&filter.Filter{}).Where("experiment_id", filter.Eq, suite.ExperimentID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveExperimentTool(ctx, suite.ExperimentID, suite.MCPToolID)
				return err
			},
			delete: func() error {
				return s.Store.DeleteExperimentTool(ctx, suite.ExperimentID, suite.MCPToolID)
			},
			duplicate: func() error {
				return s.Store.CreateExperimentTool(ctx, suite.NewExperimentTool())
			},
		},
		{
			name: "GenerationMedia",
			create: func() error {
				return s.Store.CreateGenerationMedia(ctx, suite.NewGenerationMedia())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListGenerationMedia(ctx, (&filter.Filter{}).Where("generation_id", filter.Eq, suite.GenerationID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveGenerationMedia(ctx, suite.GenerationID, suite.MediaID)
				return err
			},
			delete: func() error {
				return s.Store.DeleteGenerationMedia(ctx, suite.GenerationID, suite.MediaID)
			},
			duplicate: func() error {
				return s.Store.CreateGenerationMedia(ctx, suite.NewGenerationMedia())
			},
		},
		{
			name: "IntegrationCategory",
			create: func() error {
				return s.Store.CreateIntegrationCategory(ctx, suite.NewIntegrationCategory())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListIntegrationCategories(ctx, (&filter.Filter{}).Where("integration_id", filter.Eq, suite.IntegrationID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveIntegrationCategory(ctx, suite.IntegrationID, suite.CategoryID)
				return err
			},
			delete: func() error {
				return s.Store.DeleteIntegrationCategory(ctx, suite.IntegrationID, suite.CategoryID)
			},
			duplicate: func() error {
				return s.Store.CreateIntegrationCategory(ctx, suite.NewIntegrationCategory())
			},
		},
		{
			name: "TestCaseAttachment",
			create: func() error {
				return s.Store.CreateTestCaseAttachment(ctx, suite.NewTestCaseAttachment())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListTestCaseAttachments(ctx, (&filter.Filter{}).Where("test_case_version_id", filter.Eq, suite.TestCaseVersionID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveTestCaseAttachment(ctx, suite.TestCaseVersionID, suite.MediaID)
				return err
			},
			delete: func() error {
				return s.Store.DeleteTestCaseAttachment(ctx, suite.TestCaseVersionID, suite.MediaID)
			},
			duplicate: func() error {
				return s.Store.CreateTestCaseAttachment(ctx, suite.NewTestCaseAttachment())
			},
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			require.NoError(t, tc.create())

			count, err := tc.list()
			require.NoError(t, err)
			require.GreaterOrEqual(t, count, 1)

			require.NoError(t, tc.retrieve())
			dupErr := tc.duplicate()
			require.Error(t, dupErr)
			require.True(t,
				errors.Is(dupErr, terrors.ErrAlreadyExists) || errors.Is(dupErr, terrors.ErrInvalidIdentifier),
				"duplicate pair: %v", dupErr,
			)

			require.NoError(t, tc.delete())

			_, err = tc.list()
			require.NoError(t, err)
			require.ErrorIs(t, tc.retrieve(), tidal.ErrNotFound)
		})
	}
}

// TestAssociationRetrieveNotFound verifies composite retrieve returns [tidal.ErrNotFound]
// when the key pair does not exist.
func (s *storeSuite) TestAssociationRetrieveNotFound() {
	ctx := s.Context()
	missing, _ := ulid.UUID("00000000-0000-4000-8000-000000000099")

	_, err := s.Store.RetrieveTaskTestCase(ctx, suite.TaskID, missing)
	require.Error(s.T(), err)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

//=============================================================================
// Mutable composite rows
//=============================================================================

// TestMutableCompositeCRUDRoundTrips verifies create, list, retrieve, update, and delete
// for each mutable composite-key model, and that duplicate pairs are rejected.
func (s *storeSuite) TestMutableCompositeCRUDRoundTrips() {
	ctx := s.Context()
	t := s.T()

	cases := []struct {
		name      string
		create    func() error
		list      func() (int, error)
		retrieve  func() error
		update    func() error
		delete    func() error
		duplicate func() error
	}{
		{
			name: "TaskEnvironment",
			create: func() error {
				return s.Store.CreateTaskEnvironment(ctx, suite.NewTaskEnvironment())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListTaskEnvironments(ctx, (&filter.Filter{}).Where("task_version_id", filter.Eq, suite.TaskVersionID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveTaskEnvironment(ctx, suite.TaskVersionID, suite.EnvironmentID)
				return err
			},
			update: func() error {
				row, err := s.Store.RetrieveTaskEnvironment(ctx, suite.TaskVersionID, suite.EnvironmentID)
				if err != nil {
					return err
				}
				suite.UpdateTaskEnvironment(row)
				return s.Store.UpdateTaskEnvironment(ctx, row)
			},
			delete: func() error {
				return s.Store.DeleteTaskEnvironment(ctx, suite.TaskVersionID, suite.EnvironmentID)
			},
			duplicate: func() error {
				return s.Store.CreateTaskEnvironment(ctx, suite.NewTaskEnvironment())
			},
		},
		{
			name: "ExperimentTestCase",
			create: func() error {
				return s.Store.CreateExperimentTestCase(ctx, suite.NewExperimentTestCase())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListExperimentTestCases(ctx, (&filter.Filter{}).Where("experiment_id", filter.Eq, suite.ExperimentID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveExperimentTestCase(ctx, suite.ExperimentID, suite.TestCaseVersionID)
				return err
			},
			update: func() error {
				row, err := s.Store.RetrieveExperimentTestCase(ctx, suite.ExperimentID, suite.TestCaseVersionID)
				if err != nil {
					return err
				}
				suite.UpdateExperimentTestCase(row)
				return s.Store.UpdateExperimentTestCase(ctx, row)
			},
			delete: func() error {
				return s.Store.DeleteExperimentTestCase(ctx, suite.ExperimentID, suite.TestCaseVersionID)
			},
			duplicate: func() error {
				return s.Store.CreateExperimentTestCase(ctx, suite.NewExperimentTestCase())
			},
		},
		{
			name: "Score",
			create: func() error {
				return s.Store.CreateScore(ctx, suite.NewScore())
			},
			list: func() (int, error) {
				rows, err := s.Store.ListScores(ctx, (&filter.Filter{}).Where("generation_id", filter.Eq, suite.GenerationID))
				return len(rows), err
			},
			retrieve: func() error {
				_, err := s.Store.RetrieveScore(ctx, suite.UserAID, suite.GenerationID, suite.MetricID)
				return err
			},
			update: func() error {
				row, err := s.Store.RetrieveScore(ctx, suite.UserAID, suite.GenerationID, suite.MetricID)
				if err != nil {
					return err
				}
				suite.UpdateScore(row)
				return s.Store.UpdateScore(ctx, row)
			},
			delete: func() error {
				return s.Store.DeleteScore(ctx, suite.UserAID, suite.GenerationID, suite.MetricID)
			},
			duplicate: func() error {
				return s.Store.CreateScore(ctx, suite.NewScore())
			},
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			require.NoError(t, tc.create())

			count, err := tc.list()
			require.NoError(t, err)
			require.GreaterOrEqual(t, count, 1)

			require.NoError(t, tc.retrieve())
			require.NoError(t, tc.update())

			retrievedAfterUpdate, err := tc.list()
			require.NoError(t, err)
			require.GreaterOrEqual(t, retrievedAfterUpdate, 1)

			dupErr := tc.duplicate()
			require.Error(t, dupErr)
			require.True(t,
				errors.Is(dupErr, terrors.ErrAlreadyExists) || errors.Is(dupErr, terrors.ErrInvalidIdentifier),
				"duplicate pair: %v", dupErr,
			)

			require.NoError(t, tc.delete())

			_, err = tc.list()
			require.NoError(t, err)
			require.ErrorIs(t, tc.retrieve(), tidal.ErrNotFound)
		})
	}
}

// TestMutableCompositeRetrieveNotFound verifies composite retrieve on a three-part key
// returns [tidal.ErrNotFound] when the metric id is missing.
func (s *storeSuite) TestMutableCompositeRetrieveNotFound() {
	ctx := s.Context()
	missing, _ := ulid.UUID("00000000-0000-4000-8000-000000000099")

	_, err := s.Store.RetrieveScore(ctx, suite.UserAID, suite.GenerationID, missing)
	require.Error(s.T(), err)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestTaskEnvironmentUpdatePreservesKeys verifies update changes mutable fields but leaves
// the composite key columns unchanged.
func (s *storeSuite) TestTaskEnvironmentUpdatePreservesKeys() {
	ctx := s.Context()
	t := s.T()

	require.NoError(t, s.Store.CreateTaskEnvironment(ctx, suite.NewTaskEnvironment()))

	row, err := s.Store.RetrieveTaskEnvironment(ctx, suite.TaskVersionID, suite.EnvironmentID)
	require.NoError(t, err)

	suite.UpdateTaskEnvironment(row)
	require.NoError(t, s.Store.UpdateTaskEnvironment(ctx, row))

	updated, err := s.Store.RetrieveTaskEnvironment(ctx, suite.TaskVersionID, suite.EnvironmentID)
	require.NoError(t, err)
	require.Equal(t, suite.TaskVersionID, updated.TaskVersionID)
	require.Equal(t, suite.EnvironmentID, updated.EnvironmentID)
	require.True(t, updated.IsDeprecated)
}
