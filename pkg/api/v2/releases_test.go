package api_test

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// TestReleaseLifecycleConversion verifies model-to-API conversion preserves
// deployed and retired timestamps and exposes the corresponding lifecycle
// fields as true.
func TestReleaseLifecycleConversion(t *testing.T) {
	deployed := time.Date(2026, 8, 11, 12, 0, 0, 0, time.UTC)
	retired := deployed.Add(time.Hour)
	release := &models.Release{
		BaseModel:  tidal.BaseModel{ID: ulid.Make(), Created: fields.Time(deployed), Modified: fields.Time(deployed)},
		TaskID:     ulid.Make(),
		Version:    semver.MustParse("1.2.3"),
		DeployedOn: sql.NullTime{Time: deployed, Valid: true},
		RetiredOn:  sql.NullTime{Time: retired, Valid: true},
	}

	out := NewRelease(release)
	require.False(t, out.IsDeployed)
	require.True(t, out.IsRetired)
	require.Equal(t, deployed, out.DeployedOn)
	require.Equal(t, retired, out.RetiredOn)

	release.RetiredOn = sql.NullTime{}
	out = NewRelease(release)
	require.True(t, out.IsDeployed)
	require.False(t, out.IsRetired)
}

// TestReleasePatchFormTracksSuppliedFields verifies PATCH decoding records
// only the mutable fields supplied by the client.
func TestReleasePatchFormTracksSuppliedFields(t *testing.T) {
	var form ReleasePatchForm
	require.NoError(t, json.Unmarshal([]byte(`{"retired_on":"2026-08-11T12:00:00Z"}`), &form))
	require.True(t, form.HasChanges())
	require.Nil(t, form.ProviderID)
	require.Nil(t, form.DeployedOn)
	require.NotNil(t, form.RetiredOn)
}
