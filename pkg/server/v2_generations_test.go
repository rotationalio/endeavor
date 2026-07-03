package server_test

import (
	"context"
	"database/sql"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation Fixtures
//=============================================================================

var generationCreateOmit = []string{"id", "created", "modified"}

// createGenerationDependencies creates the minimum related records required for generations.
func (s *v2APISuite) createGenerationDependencies() (experimentID, taskVersionID ulid.ULID) {
	ctx := context.Background()

	agent := storesuite.NewAgent()
	s.Require().NoError(s.SQLiteStore.CreateAgent(ctx, agent))

	provider := storesuite.NewProvider()
	s.Require().NoError(s.SQLiteStore.CreateProvider(ctx, provider))

	model := storesuite.NewModel()
	model.ProviderID = ulid.NullULID{ULID: provider.ID, Valid: true}
	s.Require().NoError(s.SQLiteStore.CreateModel(ctx, model))

	task := storesuite.NewTask()
	task.AgentID = agent.ID
	s.Require().NoError(s.SQLiteStore.CreateTask(ctx, task))

	experiment := storesuite.NewExperiment()
	experiment.TaskID = task.ID
	experiment.ModelID = model.ID
	s.Require().NoError(s.SQLiteStore.CreateExperiment(ctx, experiment))

	taskVersion := storesuite.NewTaskVersion()
	taskVersion.TaskID = task.ID
	taskVersion.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	s.Require().NoError(s.SQLiteStore.CreateTaskVersion(ctx, taskVersion))

	return experiment.ID, taskVersion.ID
}

// sampleGenerationPayload returns a generation create payload with one parent set.
func sampleGenerationPayload(experimentID ulid.ULID) map[string]any {
	base := storesuite.NewGeneration()
	base.TaskVersionID = ulid.NullULID{}
	base.ExperimentID = ulid.NullULID{ULID: experimentID, Valid: true}
	return mustCreatePayload(api.NewGeneration(base), generationCreateOmit...)
}

// generationUpdatePayload returns a minimal valid generation PUT body.
func generationUpdatePayload(id ulid.ULID, title string) map[string]any {
	return map[string]any{
		"id":    id.String(),
		"title": title,
	}
}

// createGenerationViaAPI creates a generation and returns the decoded response.
func (s *v2APISuite) createGenerationViaAPI(experimentID ulid.ULID) api.Generation {
	rec := s.Request(http.MethodPost, "/v2/generations", sampleGenerationPayload(experimentID))
	s.Equal(http.StatusCreated, rec.Code)
	var out api.Generation
	s.DecodeJSON(rec, &out)
	s.False(out.ID.IsZero())
	return out
}

//=============================================================================
// Generation CRUD
//=============================================================================

// TestV2GenerationsCRUD verifies create, retrieve, list, update, and delete for /v2/generations.
func (s *v2APISuite) TestV2GenerationsCRUD() {
	experimentID, _ := s.createGenerationDependencies()

	var created api.Generation
	s.Run("Create", func() {
		rec := s.Request(http.MethodPost, "/v2/generations", sampleGenerationPayload(experimentID))
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
		s.Equal(experimentID, created.ExperimentID)
		s.False(created.Created.IsZero())
		s.False(created.Modified.IsZero())
	})

	s.Run("Retrieve", func() {
		rec := s.Request(http.MethodGet, "/v2/generations/"+created.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/generations?experiment_id="+experimentID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.GenerationList
		s.DecodeJSON(rec, &list)
		s.Len(list.Generations, 1)
	})

	s.Run("ListNoParents", func() {
		rec := s.Request(http.MethodGet, "/v2/generations", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.GenerationList
		s.DecodeJSON(rec, &list)
		s.Len(list.Generations, 1)
	})

	s.Run("ListTaskVersionUnknownParent", func() {
		rec := s.Request(http.MethodGet, "/v2/generations?task_version_id="+ulid.Make().String(), nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.GenerationList
		s.DecodeJSON(rec, &list)
		s.Len(list.Generations, 0)
	})

	s.Run("Update", func() {
		rec := s.Request(http.MethodPut, "/v2/generations/"+created.ID.String(), generationUpdatePayload(
			created.ID, "Updated Generation",
		))
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, "/v2/generations/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)

		rec = s.Request(http.MethodGet, "/v2/generations/"+created.ID.String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "generation not found")
	})
}

//=============================================================================
// Generation Errors
//=============================================================================

// TestV2GenerationsErrors verifies generation validation, parse errors, and reference behavior.
func (s *v2APISuite) TestV2GenerationsErrors() {
	experimentID, taskVersionID := s.createGenerationDependencies()

	s.Run("MalformedULID", func() {
		badPath := "/v2/generations/not-a-ulid"
		for _, tc := range []struct {
			name   string
			method string
			body   any
		}{
			{"GET", http.MethodGet, nil},
			{"PUT", http.MethodPut, map[string]any{"title": "x"}},
			{"DELETE", http.MethodDelete, nil},
		} {
			s.Run(tc.name, func() {
				rec := s.Request(tc.method, badPath, tc.body)
				s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
			})
		}
	})

	s.Run("ValidationBothParents", func() {
		rec := s.Request(http.MethodPost, "/v2/generations", map[string]any{
			"experiment_id":   experimentID.String(),
			"task_version_id": taskVersionID.String(),
		})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "invalid field task_version_id: exactly one of task_version_id or experiment_id is required")
	})

	s.Run("MissingReference", func() {
		rec := s.Request(http.MethodPost, "/v2/generations", map[string]any{
			"experiment_id": ulid.Make().String(),
		})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "generation references a related record that does not exist")
	})

	s.Run("ListFilterConflict", func() {
		rec := s.Request(http.MethodGet, "/v2/generations?experiment_id="+experimentID.String()+"&task_version_id="+taskVersionID.String(), nil)
		s.AssertAPIError(rec, http.StatusBadRequest, "invalid field experiment_id: both experiment_id and task_version_id cannot be provided")
	})

	s.Run("UpdateReadOnlyParent", func() {
		generation := s.createGenerationViaAPI(experimentID)
		rec := s.Request(http.MethodPut, "/v2/generations/"+generation.ID.String(), map[string]any{
			"id":            generation.ID.String(),
			"experiment_id": experimentID.String(),
		})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "read-only field experiment_id: this field cannot be written by the user")
	})

	s.Run("MissingIDOnPut", func() {
		generation := s.createGenerationViaAPI(experimentID)
		rec := s.Request(http.MethodPut, "/v2/generations/"+generation.ID.String(), map[string]any{
			"title": "no-id",
		})
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id required for this operation")
	})

	s.Run("IDMismatchOnPut", func() {
		generation := s.createGenerationViaAPI(experimentID)
		rec := s.Request(http.MethodPut, "/v2/generations/"+generation.ID.String(), generationUpdatePayload(
			ulid.Make(), "Mismatch",
		))
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id does not match request id")
	})

	s.Run("UpdateNotFound", func() {
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/generations/"+missing.String(), generationUpdatePayload(
			missing, "Ghost",
		))
		s.AssertAPIError(rec, http.StatusNotFound, "generation not found")
	})

	s.Run("RetrieveNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/generations/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "generation not found")
	})

	s.Run("InvalidJSON", func() {
		s.Run("Create", func() {
			rec := s.RequestRaw(http.MethodPost, "/v2/generations", "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse generation data")
		})
		s.Run("Update", func() {
			generation := s.createGenerationViaAPI(experimentID)
			rec := s.RequestRaw(http.MethodPut, "/v2/generations/"+generation.ID.String(), "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse generation data")
		})
	})
}

// TestV2GenerationsDeleteRestricted maps delete-restricted store errors to HTTP conflicts.
func (s *v2APISuite) TestV2GenerationsDeleteRestricted() {
	s.useMock(func(b *mock.Store) {
		b.OnDeleteGeneration = func(ulid.ULID) (sql.Result, error) {
			return nil, errors.TidalErrDeleteRestricted
		}
	})

	rec := s.Request(http.MethodDelete, "/v2/generations/"+ulid.Make().String(), nil)
	s.AssertAPIError(rec, http.StatusConflict, "generation cannot be deleted because other records depend on it")
}
