package models_test

import (
	"database/sql"
	"testing"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/semver"

	"github.com/stretchr/testify/require"
)

//=============================================================================
// Release
//=============================================================================

// TestReleaseCRUDConformance verifies Release satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestReleaseCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Release]{
		Table:  "releases",
		Create: suite.NewRelease,
		Update: suite.UpdateRelease,
	})
}

// TestRelease_Validate verifies valid Releases pass validation and missing
// task, version, or Horizon data is rejected.
func TestRelease_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		release := &Release{
			TaskID:        suite.MockULID,
			EnvironmentID: suite.MockULID,
			Version:       semver.MustParse("1.0.0"),
			Horizon:       fields.JSONB(`{"task":"valid"}`),
		}
		require.NoError(t, release.Validate(0))
	})

	t.Run("MissingTaskID", func(t *testing.T) {
		release := &Release{
			Version: semver.MustParse("1.0.0"),
			Horizon: fields.JSONB(`{"task":"valid"}`),
		}
		require.ErrorIs(t, release.Validate(0), errors.ErrMissingTaskID)
	})

	t.Run("MissingVersion", func(t *testing.T) {
		release := &Release{
			TaskID:  suite.MockULID,
			Horizon: fields.JSONB(`{"task":"valid"}`),
		}
		require.ErrorIs(t, release.Validate(0), errors.ErrSemanticVersion)
	})

	t.Run("MissingHorizon", func(t *testing.T) {
		release := &Release{
			TaskID:  suite.MockULID,
			Version: semver.MustParse("1.0.0"),
		}
		require.ErrorIs(t, release.Validate(0), errors.ErrNoHorizon)
	})
}

// TestReleaseLifecycleHelpers verifies a retired Release is not considered
// deployed even when it has a deployed timestamp.
func TestReleaseLifecycleHelpers(t *testing.T) {
	release := &Release{
		DeployedOn: sql.NullTime{Time: time.Now(), Valid: true},
	}
	require.True(t, release.IsDeployed())

	release.RetiredOn = sql.NullTime{Time: time.Now(), Valid: true}
	require.True(t, release.IsRetired())
	require.False(t, release.IsDeployed())
}

// TestSortReleasesByLiveVersion verifies live releases appear before retired
// ones, with semantic versions descending within each group.
func TestSortReleasesByLiveVersion(t *testing.T) {
	now := time.Now()
	live := func(version string) *Release {
		return &Release{
			Version:    semver.MustParse(version),
			DeployedOn: sql.NullTime{Time: now, Valid: true},
		}
	}
	retired := func(version string) *Release {
		return &Release{
			Version:    semver.MustParse(version),
			DeployedOn: sql.NullTime{Time: now, Valid: true},
			RetiredOn:  sql.NullTime{Time: now, Valid: true},
		}
	}

	releases := []*Release{
		retired("1.10.0"),
		live("1.1.0"),
		retired("1.2.0"),
		live("1.10.0"),
		live("1.2.0"),
		retired("1.1.0"),
	}
	SortReleasesByLiveVersion(releases)

	require.Equal(t, []string{"1.10.0", "1.2.0", "1.1.0", "1.10.0", "1.2.0", "1.1.0"}, []string{
		releases[0].Version.String(),
		releases[1].Version.String(),
		releases[2].Version.String(),
		releases[3].Version.String(),
		releases[4].Version.String(),
		releases[5].Version.String(),
	})
	require.True(t, releases[0].IsDeployed())
	require.True(t, releases[1].IsDeployed())
	require.True(t, releases[2].IsDeployed())
	require.True(t, releases[3].IsRetired())
	require.True(t, releases[4].IsRetired())
	require.True(t, releases[5].IsRetired())
}
