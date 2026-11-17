package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Exercises attachment associations on generation collection and detail responses.
func (s *ServerTestSuite) TestGenerationAttachments() {
	ctx := s.Context()

	// Use a dedicated experiment so the list response contains only the generation
	// created below, independent of other fixture records.
	experiment := storesuite.NewExperiment()
	require.NoError(s.T(), s.DBStore.CreateExperiment(ctx, experiment))

	generation := storesuite.NewGeneration()
	generation.ReleaseID = ulid.NullULID{}
	generation.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(s.T(), s.DBStore.CreateGeneration(ctx, generation))

	// Distinct media records make it possible to verify that the API preserves
	// the input/output role of each generation_media association.
	input := storesuite.NewMedia()
	require.NoError(s.T(), s.DBStore.CreateMedia(ctx, input))
	output := storesuite.NewMedia()
	require.NoError(s.T(), s.DBStore.CreateMedia(ctx, output))

	inputLink := storesuite.NewGenerationMedia()
	inputLink.GenerationID = generation.ID
	inputLink.MediaID = input.ID
	inputLink.IsOutput = false
	require.NoError(s.T(), s.DBStore.CreateGenerationMedia(ctx, inputLink))
	outputLink := storesuite.NewGenerationMedia()
	outputLink.GenerationID = generation.ID
	outputLink.MediaID = output.ID
	outputLink.IsOutput = true
	require.NoError(s.T(), s.DBStore.CreateGenerationMedia(ctx, outputLink))

	// Validate the shared fixture through the store before checking HTTP responses.
	storedGeneration, err := s.DBStore.RetrieveGeneration(ctx, generation.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), storedGeneration.InputAttachments, 1)
	require.Len(s.T(), storedGeneration.OutputAttachments, 1)
	stored, err := s.DBStore.ListGenerations(ctx, filter.Where("experiment_id", filter.Eq, experiment.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), stored, 1)

	// Collection responses summarize generations.
	s.Run("List", func() {
		response := s.Request(http.MethodGet, fmt.Sprintf("/v2/generations?experiment_id=%s", experiment.ID), nil)
		require.Equal(s.T(), http.StatusOK, response.Code)

		var result api.GenerationList
		s.DecodeJSON(response, &result)
		require.Len(s.T(), result.Generations, 1)
		require.Equal(s.T(), generation.ID, result.Generations[0].ID)
		require.Equal(s.T(), "conformance output", result.Generations[0].OutputText)

		var rawList struct {
			Generations []map[string]json.RawMessage `json:"generations"`
		}
		require.NoError(s.T(), json.Unmarshal(response.Body.Bytes(), &rawList))
		require.Len(s.T(), rawList.Generations, 1)

		// Association fields are omitted so their absence is not mistaken for
		// a generation with no attachments.
		require.NotContains(s.T(), rawList.Generations[0], "input_attachments")
		require.NotContains(s.T(), rawList.Generations[0], "output_attachments")
	})

	// Detail responses include both associations, with IDs matching the linked
	// media records and each record in the correct input/output collection.
	s.Run("Retrieve", func() {
		response := s.Request(http.MethodGet, "/v2/generations/"+generation.ID.String(), nil)
		require.Equal(s.T(), http.StatusOK, response.Code)

		var detail api.Generation
		s.DecodeJSON(response, &detail)
		require.Len(s.T(), detail.InputAttachments, 1)
		require.Equal(s.T(), input.ID, detail.InputAttachments[0].ID)
		require.Len(s.T(), detail.OutputAttachments, 1)
		require.Equal(s.T(), output.ID, detail.OutputAttachments[0].ID)
	})
}

// Checks that generation listings include the expected fields.
func (s *ServerTestSuite) TestListGenerations() {
	ctx := s.Context()
	experiment := storesuite.NewExperiment()
	require.NoError(s.T(), s.DBStore.CreateExperiment(ctx, experiment))

	generation := storesuite.NewGeneration()
	generation.ReleaseID = ulid.NullULID{}
	generation.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(s.T(), s.DBStore.CreateGeneration(ctx, generation))

	listPath := fmt.Sprintf("/v2/generations?experiment_id=%s", experiment.ID)
	response := s.Request(http.MethodGet, listPath, nil)
	require.Equal(s.T(), http.StatusOK, response.Code)

	var list api.GenerationList
	s.DecodeJSON(response, &list)
	require.Equal(s.T(), experiment.ID, list.ExperimentID)
	require.Len(s.T(), list.Generations, 1)
	require.Equal(s.T(), generation.ID, list.Generations[0].ID)
	require.Equal(s.T(), experiment.ID, list.Generations[0].ExperimentID)
	require.Equal(s.T(), generation.Title.String, list.Generations[0].Title)
	require.Equal(s.T(), generation.Started.Time(), list.Generations[0].Started)
	require.Equal(s.T(), "conformance output", list.Generations[0].OutputText)
}

// Ensures that getting a generation returns the expected fields.
func (s *ServerTestSuite) TestGetGeneration() {
	ctx := s.Context()
	experiment := storesuite.NewExperiment()
	require.NoError(s.T(), s.DBStore.CreateExperiment(ctx, experiment))

	older := storesuite.NewGeneration()
	older.ReleaseID = ulid.NullULID{}
	older.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(s.T(), s.DBStore.CreateGeneration(ctx, older))

	generation := storesuite.NewGeneration()
	generation.ReleaseID = ulid.NullULID{}
	generation.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(s.T(), s.DBStore.CreateGeneration(ctx, generation))

	newer := storesuite.NewGeneration()
	newer.ReleaseID = ulid.NullULID{}
	newer.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(s.T(), s.DBStore.CreateGeneration(ctx, newer))

	response := s.Request(http.MethodGet, "/v2/generations/"+generation.ID.String(), nil)
	require.Equal(s.T(), http.StatusOK, response.Code)

	var detail api.Generation
	s.DecodeJSON(response, &detail)
	require.Equal(s.T(), generation.ID, detail.ID)
	require.Equal(s.T(), experiment.ID, detail.ExperimentID)
	require.Equal(s.T(), generation.Title.String, detail.Title)
	require.Equal(s.T(), generation.Error.String, detail.Error)
	require.Equal(s.T(), generation.Started.Time(), detail.Started)
	require.Equal(s.T(), newer.ID, detail.PrevID)
	require.Equal(s.T(), older.ID, detail.NextID)
	require.Equal(s.T(), "conformance output", detail.OutputText)
}

// TestV2GenerationsEndpoints tests all generation endpoints.
func (s *ServerTestSuite) TestV2GenerationsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 generation endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2GenerationsErrors tests error handling for generation endpoints.
func (s *ServerTestSuite) TestV2GenerationsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 generation endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2GenerationEndpointTODOPlaceholders(_ *testing.T) {}
