package operations_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Checks both parent filters return the expected generation output.
func TestListGenerations(t *testing.T) {
	// Arrange one generation visible through either parent selector.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	experimentID, releaseID, generationID := ulid.Make(), ulid.Make(), ulid.Make()
	backend.OnListGenerations = func(filter.ListFilter) (tidal.Cursor[*models.Generation], error) {
		return mock.SliceCursor([]*models.Generation{{
			BaseModel:    tidal.BaseModel{ID: generationID},
			ExperimentID: ulid.NullULID{ULID: experimentID, Valid: true},
			ReleaseID:    ulid.NullULID{ULID: releaseID, Valid: true},
			OutputText:   sql.NullString{String: "completed output", Valid: true},
		}}), nil
	}

	for _, test := range []struct {
		name  string
		query *api.GenerationListQuery
	}{
		{name: "experiment", query: &api.GenerationListQuery{ExperimentID: experimentID}},
		{name: "release", query: &api.GenerationListQuery{ReleaseID: releaseID}},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Verify the shared result includes its identifying output fields.
			out, err := operations.ListGenerations(context.Background(), st, test.query)
			require.NoError(t, err)
			require.Len(t, out.Generations, 1)
			require.Equal(t, generationID, out.Generations[0].ID)
			require.Equal(t, "completed output", out.Generations[0].OutputText)
		})
	}
}

// Checks detail conversion preserves output and neighboring IDs.
func TestGetGeneration(t *testing.T) {
	// Arrange a detail record and its neighboring rows.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	generationID, previousID, nextID := ulid.Make(), ulid.Make(), ulid.Make()
	backend.OnRetrieveGeneration = func(id ulid.ULID) (*models.Generation, error) {
		require.Equal(t, generationID, id)
		return &models.Generation{
			BaseModel:  tidal.BaseModel{ID: generationID},
			OutputText: sql.NullString{String: "generation output", Valid: true},
		}, nil
	}
	backend.OnRetrievePrevNextGenerations = func(*models.Generation) (*models.Generation, *models.Generation, error) {
		return &models.Generation{BaseModel: tidal.BaseModel{ID: previousID}}, &models.Generation{BaseModel: tidal.BaseModel{ID: nextID}}, nil
	}

	out, err := operations.GetGeneration(context.Background(), st, generationID)

	require.NoError(t, err)
	require.Equal(t, generationID, out.ID)
	require.Equal(t, "generation output", out.OutputText)
	require.Equal(t, previousID, out.PrevID)
	require.Equal(t, nextID, out.NextID)
}
