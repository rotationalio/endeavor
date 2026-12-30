package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// TestCaseVersion
//=============================================================================

// TestTestCaseVersionCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestTestCaseVersionCRUDRoundTrip() {
	ctx := s.Context()

	version := suite.NewTestCaseVersion()
	version.ID = ulid.MakeSecure()
	require.NoError(s.T(), s.Store.CreateTestCaseVersion(ctx, version))
	require.False(s.T(), version.ID.IsZero())

	rows, err := s.Store.ListTestCaseVersions(ctx, filter.Where("id", filter.Eq, version.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), version.Version, rows[0].Version)

	retrieved, err := s.Store.RetrieveTestCaseVersion(ctx, version.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), version.Version, retrieved.Version)

	suite.UpdateTestCaseVersion(retrieved)
	require.NoError(s.T(), s.Store.UpdateTestCaseVersion(ctx, retrieved))

	updated, err := s.Store.RetrieveTestCaseVersion(ctx, version.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.ContextType, updated.ContextType)

	require.NoError(s.T(), s.Store.DeleteTestCaseVersion(ctx, version.ID))

	_, err = s.Store.RetrieveTestCaseVersion(ctx, version.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestTestCaseVersionMissingTestCase verifies create rejects a missing test case reference.
func (s *storeSuite) TestTestCaseVersionMissingTestCase() {
	version := suite.NewTestCaseVersion()
	version.ID = ulid.MakeSecure()
	version.TestCaseID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateTestCaseVersion(s.Context(), version), terrors.ErrMissingReference)
}

func (s *storeSuite) TestLatestTestCaseVersionHistory() {
	ctx := s.Context()
	require := s.Require()
	tc := suite.NewTestCase()
	require.NoError(s.Store.CreateTestCase(ctx, tc), "create a test case without versions")

	for _, number := range []int{1, 2} {
		version := suite.NewTestCaseVersion()
		version.TestCaseID = tc.ID
		version.Version = number
		require.NoError(s.Store.CreateTestCaseVersion(ctx, version), "create version %d", number)

		latest, err := s.Store.RetrieveLatestTestCaseVersion(ctx, tc.ID)
		require.NoError(err, "retrieve the latest version after inserting version %d", number)
		require.Equal(version.ID, latest.ID, "the highest numbered version should be returned")
		require.Equal(number == 2, latest.HasOlderVersions, "version 1 alone must not imply an older record")
	}
}
