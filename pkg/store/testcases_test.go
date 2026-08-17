package store_test

import (
	"database/sql"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/store/suite/testdata"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// TestCase
//=============================================================================

// TestTestCaseCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestTestCaseCRUDRoundTrip() {
	ctx := s.Context()

	testCase := suite.NewTestCase()
	testCase.GoldenExample = ulid.NullULID{}
	require.NoError(s.T(), s.Store.CreateTestCase(ctx, testCase))
	require.False(s.T(), testCase.ID.IsZero())

	rows, err := s.Store.ListTestCases(ctx, filter.Where("id", filter.Eq, testCase.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), testCase.Title, rows[0].Title)

	retrieved, err := s.Store.RetrieveTestCase(ctx, testCase.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), testCase.Title, retrieved.Title)

	suite.UpdateTestCase(retrieved)
	require.NoError(s.T(), s.Store.UpdateTestCase(ctx, retrieved))

	updated, err := s.Store.RetrieveTestCase(ctx, testCase.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.Title, updated.Title)

	require.NoError(s.T(), s.Store.DeleteTestCase(ctx, testCase.ID))

	_, err = s.Store.RetrieveTestCase(ctx, testCase.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestTestCaseDeleteCascadesVersions verifies test case versions are removed when
// the parent test case is deleted (ON DELETE CASCADE on test_case_versions.test_case_id).
func (s *storeSuite) TestTestCaseDeleteCascadesVersions() {
	ctx := s.Context()
	t := s.T()

	s.applyTestFixture("test_case_cascade_versions.sql")
	require.NoError(t, s.Store.DeleteTestCase(ctx, testdata.TestCaseCascadeID))

	_, err := s.Store.RetrieveTestCaseVersion(ctx, testdata.TestCaseVersionCascadeID)
	require.ErrorIs(t, err, tidal.ErrNotFound)
}

func (s *storeSuite) TestCreateCompassTestCases() {
	ctx := s.Context()
	t := s.T()

	task := suite.NewTask()
	require.NoError(t, s.Store.CreateTask(ctx, task))

	testCase := suite.NewTestCase()
	testCaseVersion := suite.NewTestCaseVersion()

	err := s.Store.CreateCompassTestCase(ctx, task.ID, testCase, testCaseVersion)
	require.NoError(t, err)
	require.False(t, testCase.ID.IsZero())
	require.False(t, testCaseVersion.ID.IsZero())
}

// TestListTestCasesForTaskPreservesTaskIDFilter verifies that the task ID
// filter supplied by the caller is combined with the context type filter.
func (s *storeSuite) TestListTestCasesForTaskPreservesTaskIDFilter() {
	ctx := s.Context()
	t := s.T()

	// Create the primary task and test case attached to that task

	task := suite.NewTask()
	require.NoError(t, s.Store.CreateTask(ctx, task))

	testCase := suite.NewTestCase()
	testCaseVersion := suite.NewTestCaseVersion()
	require.NoError(t, s.Store.CreateTestCase(ctx, testCase))
	testCaseVersion.TestCaseID = testCase.ID
	require.NoError(t, s.Store.CreateTestCaseVersion(ctx, testCaseVersion))
	require.NoError(t, s.Store.CreateTaskTestCase(ctx, &models.TaskTestCase{
		TaskID:     task.ID,
		TestCaseID: testCase.ID,
	}))

	// Create the 'other' task and test case attached to that task

	otherTask := suite.NewTask()
	require.NoError(t, s.Store.CreateTask(ctx, otherTask))

	otherCase := suite.NewTestCase()
	otherCaseVersion := suite.NewTestCaseVersion()
	require.NoError(t, s.Store.CreateTestCase(ctx, otherCase))
	otherCaseVersion.TestCaseID = otherCase.ID
	require.NoError(t, s.Store.CreateTestCaseVersion(ctx, otherCaseVersion))
	require.NoError(t, s.Store.CreateTaskTestCase(ctx, &models.TaskTestCase{
		TaskID:     otherTask.ID,
		TestCaseID: otherCase.ID,
	}))

	// Ensure that each task only lists it's own test cases

	q := &api.TestCaseListQuery{}

	rows, err := s.Store.ListTestCasesForTask(
		ctx,
		sql.Named("task_id", task.ID),
		q.Filter(),
		media.Type(testCaseVersion.ContextType),
		testCaseVersion.InputModality,
	)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, testCase.ID, rows[0].ID, "associated to the wrong test case ID")

	rows, err = s.Store.ListTestCasesForTask(
		ctx,
		sql.Named("task_id", otherTask.ID),
		q.Filter(),
		media.Type(otherCaseVersion.ContextType),
		otherCaseVersion.InputModality,
	)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, otherCase.ID, rows[0].ID, "associated to the wrong test case ID")
}
