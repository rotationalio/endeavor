package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

//=============================================================================
// TaskVersion
//=============================================================================

// TestTaskVersionCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestTaskVersionCRUDRoundTrip() {
	ctx := s.Context()

	version := suite.NewTaskVersion()
	version.Version = semver.MustParse("2.0.0")
	require.NoError(s.T(), s.Store.CreateTaskVersion(ctx, version))
	require.False(s.T(), version.ID.IsZero())

	rows, err := s.Store.ListTaskVersions(ctx, (&filter.Filter{}).Where("id", filter.Eq, version.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), version.Version.String(), rows[0].Version.String())

	retrieved, err := s.Store.RetrieveTaskVersion(ctx, version.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), version.Version.String(), retrieved.Version.String())

	suite.UpdateTaskVersion(retrieved)
	require.NoError(s.T(), s.Store.UpdateTaskVersion(ctx, retrieved))

	updated, err := s.Store.RetrieveTaskVersion(ctx, version.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.UsageID, updated.UsageID)

	require.NoError(s.T(), s.Store.DeleteTaskVersion(ctx, version.ID))

	_, err = s.Store.RetrieveTaskVersion(ctx, version.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestTaskVersionMissingTask verifies create rejects a missing task reference.
func (s *storeSuite) TestTaskVersionMissingTask() {
	version := suite.NewTaskVersion()
	version.TaskID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateTaskVersion(s.Context(), version), terrors.ErrMissingReference)
}

// TestTaskVersionDeleteRestricted verifies a task version referenced by a generation cannot be deleted.
func (s *storeSuite) TestTaskVersionDeleteRestricted() {
	ctx := s.Context()

	generation := suite.NewGeneration()
	generation.ExperimentID = ulid.NullULID{}
	require.NoError(s.T(), s.Store.CreateGeneration(ctx, generation))

	require.ErrorIs(s.T(), s.Store.DeleteTaskVersion(ctx, suite.TaskVersionID), terrors.ErrDeleteRestricted)
}
