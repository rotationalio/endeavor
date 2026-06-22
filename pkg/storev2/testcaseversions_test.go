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
// TestCaseVersion
//=============================================================================

// TestTestCaseVersionCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestTestCaseVersionCRUDRoundTrip() {
	ctx := s.Context()

	version := suite.NewTestCaseVersion()
	version.ID = ulid.MakeSecure()
	require.NoError(s.T(), s.Store.CreateTestCaseVersion(ctx, version))
	require.False(s.T(), version.ID.IsZero())

	rows, err := s.Store.ListTestCaseVersions(ctx, (&filter.Filter{}).Where("id", filter.Eq, version.ID))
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
	require.Equal(s.T(), retrieved.InputType, updated.InputType)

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
