package suite

import (
	"sync"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

var (
	lvMu        sync.Mutex
	lastVersion = semver.MustParse("1.0.0")
)

// NewRelease returns a release row for conformance tests.
func NewRelease() *models.Release {
	lvMu.Lock()
	defer lvMu.Unlock()

	lastVersion.Minor++
	version := semver.Version{
		Major: lastVersion.Major,
		Minor: lastVersion.Minor,
		Patch: lastVersion.Patch,
	}

	return &models.Release{
		TaskID:        TaskID,
		ExperimentID:  ulid.NullULID{ULID: ExperimentID, Valid: true},
		EnvironmentID: EnvironmentID,
		UsageID:       ulid.NullULID{},
		Version:       version,
		Horizon:       fields.JSONB(`{"task":"conformance"}`),
	}
}

// UpdateRelease mutates a release row for update roundtrip tests.
func UpdateRelease(t *models.Release) {
	t.UsageID = ulid.NullULID{}
}
