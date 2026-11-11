package api_test

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Verifies model-to-API conversion preserves deployed and retired timestamps
// and exposes the corresponding lifecycle fields as true.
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

// Verifies PATCH decoding records only the mutable fields supplied by the
// client.
func TestReleaseUpdatePatchTracksSuppliedFields(t *testing.T) {
	var form ReleaseUpdate
	require.NoError(t, json.Unmarshal([]byte(`{"retired_on":"2026-08-11T12:00:00Z"}`), &form))
	require.True(t, form.HasChanges())
	require.Nil(t, form.ProviderID)
	require.Nil(t, form.DeployedOn)
	require.NotNil(t, form.RetiredOn)
}

// Verifies PATCH preserves omitted fields while PUT clears them.
func TestReleaseUpdatePatchAndPut(t *testing.T) {
	// Start with all mutable fields populated to distinguish PATCH from PUT.
	deployed := time.Date(2026, 8, 11, 12, 0, 0, 0, time.UTC)
	retired := deployed.Add(time.Hour)
	patchRetired := retired.Add(time.Hour)
	providerID := ulid.Make()
	release := &models.Release{
		ProviderID: ulid.NullULID{ULID: providerID, Valid: true},
		DeployedOn: sql.NullTime{Time: deployed, Valid: true},
		RetiredOn:  sql.NullTime{Time: retired, Valid: true},
	}

	// PATCH updates the supplied retirement time and preserves omitted fields.
	patch := &ReleaseUpdate{RetiredOn: &patchRetired}
	require.NoError(t, patch.Patch(release))
	require.Equal(t, deployed, release.DeployedOn.Time)
	require.Equal(t, patchRetired, release.RetiredOn.Time)
	require.Equal(t, providerID, release.ProviderID.ULID)

	// PUT clears omitted mutable fields.
	put := &ReleaseUpdate{}
	require.NoError(t, put.Put(release))
	require.False(t, release.DeployedOn.Valid)
	require.False(t, release.RetiredOn.Valid)
	require.False(t, release.ProviderID.Valid)
}

// Verifies singular and plural identifier filters are merged and deduplicated
// before being added to the database filter.
func TestReleaseListQueryMergesIdentifierFilters(t *testing.T) {
	agentID := ulid.Make()
	taskID := ulid.Make()
	environmentID := ulid.Make()
	experimentID := ulid.Make()

	query := ReleaseListQuery{
		AgentID:       agentID,
		AgentIDs:      []ulid.ULID{agentID},
		TaskID:        taskID,
		TaskIDs:       []ulid.ULID{taskID, ulid.Make()},
		EnvironmentID: environmentID,
		ExperimentIDs: []ulid.ULID{experimentID},
	}

	filter := query.Filter()

	require.Contains(t, filter.Clause(), "task_id IN")
	require.Contains(t, filter.Clause(), "environment_id IN")
	require.Contains(t, filter.Clause(), "experiment_id IN")
	require.Len(t, filter.Params(), 4) // two tasks, environment, experiment
	require.Len(t, query.TaskIDs, 2)
	require.Len(t, query.AgentIDs, 1)
	require.Len(t, query.EnvironmentIDs, 1)
	require.Len(t, query.ExperimentIDs, 1)
}

// Verifies each supported Release list option produces the expected database
// filter behavior, including precedence and mutually exclusive options.
// Verifies attachment media types are derived per modality and that JSON, a context
// type, is not offered as an attachment.
func TestInputMimeTypes(t *testing.T) {
	require.Empty(t, InputMimeTypes(0, ""))
	require.Equal(t, []string{"text/*"}, InputMimeTypes(modality.Text, ""))
	require.Equal(t, []string{"text/markdown"}, InputMimeTypes(modality.Text, "text/markdown"))
	require.Equal(t, []string{"application/json"}, InputMimeTypes(modality.Text, "application/json"))
	require.Equal(t, []string{"image/*"}, InputMimeTypes(modality.Image, ""))
	require.Equal(t, []string{"audio/*", "video/*"}, InputMimeTypes(modality.Audio|modality.Video, ""))
	require.Equal(t, []string{"application/*"}, InputMimeTypes(modality.Document, ""))
	require.Empty(t, InputMimeTypes(modality.Spatial, ""))
}

// Verifies release query options produce the expected pagination, identifier,
// version, and lifecycle filter clauses.
func TestReleaseListQueryFilterOptions(t *testing.T) {
	taskID := ulid.Make()
	environmentID := ulid.Make()
	experimentID := ulid.Make()
	after := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	before := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	deployed := true
	notDeployed := false
	retired := true
	notRetired := false

	tests := []struct {
		name    string
		query   ReleaseListQuery
		include []string
		exclude []string
	}{
		{
			name:  "default pagination and ordering",
			query: ReleaseListQuery{},
			include: []string{
				"LIMIT",
				"OFFSET",
				"ORDER BY",
			},
		},
		{
			name: "custom pagination and ordering",
			query: ReleaseListQuery{
				PageQuery: paging.PageQuery{
					PageSize: 10,
					Offset:   5,
					OrderBy:  []string{"version"},
				},
			},
			include: []string{"LIMIT 10 OFFSET 5", "ORDER BY version"},
		},
		{
			name: "identifier filters",
			query: ReleaseListQuery{
				TaskID:        taskID,
				TaskIDs:       []ulid.ULID{taskID, ulid.Make()},
				EnvironmentID: environmentID,
				ExperimentIDs: []ulid.ULID{experimentID},
			},
			include: []string{
				"task_id IN",
				"environment_id IN",
				"experiment_id IN",
			},
		},
		{
			name: "exact version takes precedence",
			query: ReleaseListQuery{
				Version:    "1.2.3",
				VersionMin: "1.0.0",
				VersionMax: "2.0.0",
			},
			include: []string{"version ="},
			exclude: []string{"version >=", "version <="},
		},
		{
			name: "version range",
			query: ReleaseListQuery{
				VersionMin: "1.2.0",
				VersionMax: "2.0.0",
			},
			include: []string{"version >=", "version <="},
		},
		{
			name: "created and modified timestamps",
			query: ReleaseListQuery{
				CreatedAfter:   after,
				CreatedBefore:  before,
				ModifiedAfter:  after,
				ModifiedBefore: before,
			},
			include: []string{
				"created >=",
				"created <=",
				"modified >=",
				"modified <=",
			},
		},
		{
			name: "deployed state and timestamps",
			query: ReleaseListQuery{
				Deployed:       &deployed,
				DeployedAfter:  after,
				DeployedBefore: before,
			},
			include: []string{
				"deployed_on IS NOT NULL",
				"deployed_on >=",
				"deployed_on <=",
			},
		},
		{
			name: "not deployed state",
			query: ReleaseListQuery{
				Deployed: &notDeployed,
			},
			include: []string{"deployed_on IS NULL"},
		},
		{
			name: "retired state and timestamps",
			query: ReleaseListQuery{
				Retired:       &retired,
				RetiredAfter:  after,
				RetiredBefore: before,
			},
			include: []string{
				"retired_on IS NOT NULL",
				"retired_on >=",
				"retired_on <=",
			},
		},
		{
			name: "not retired state",
			query: ReleaseListQuery{
				Retired: &notRetired,
			},
			include: []string{"retired_on IS NULL"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clause := test.query.Filter("-created").Clause()
			for _, expected := range test.include {
				require.Contains(t, clause, expected)
			}
			for _, unexpected := range test.exclude {
				require.NotContains(t, clause, unexpected)
			}
		})
	}
}
