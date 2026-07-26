package store_test

import (
	"github.com/stretchr/testify/require"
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
