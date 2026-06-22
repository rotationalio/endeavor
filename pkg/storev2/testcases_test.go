package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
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

	rows, err := s.Store.ListTestCases(ctx, (&filter.Filter{}).Where("id", filter.Eq, testCase.ID))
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

// TestTestCaseDeleteRestricted verifies a test case referenced by versions cannot be deleted.
// TODO: implement when delete policy is RESTRICT instead of CASCADE on test_case_versions.
func (s *storeSuite) TestTestCaseDeleteRestricted() {
	s.T().Skip("TODO: test_case_versions FK uses ON DELETE CASCADE")
}
