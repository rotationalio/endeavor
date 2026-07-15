package server

// JSON-only APIv2 generation routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation Handlers
//=============================================================================

// ListGenerations returns a paginated list of generations.
func (s *Server) ListGenerations(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err            error
		in             *api.GenerationListQuery
		listFilter     *filter.Filter
		out            []*models.Generation
		experimentID   ulid.ULID
		taskVersionID  ulid.ULID
		hasExperiment  bool
		hasTaskVersion bool
	)

	in = &api.GenerationListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation list query")
	}

	if experimentID, hasExperiment, err = api.ParseOptionalULID("experiment_id", in.ExperimentID); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation list query")
	}
	if taskVersionID, hasTaskVersion, err = api.ParseOptionalULID("task_version_id", in.TaskVersionID); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation list query")
	}

	if hasExperiment && hasTaskVersion {
		return api.Error(http.StatusBadRequest, errors.ValidationError(nil,
			errors.IncorrectField("experiment_id", "both experiment_id and task_version_id cannot be provided"),
		), "could not validate generation list query")
	}

	listFilter = in.Filter(DefaultListOrder)
	switch {
	case hasExperiment:
		listFilter = listFilter.Where("experiment_id", filter.Eq, experimentID)
	case hasTaskVersion:
		listFilter = listFilter.Where("task_version_id", filter.Eq, taskVersionID)
	}

	if out, err = s.store.ListGenerations(ctx, listFilter); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	c.JSON(http.StatusOK, api.NewGenerationList(out, in))
	return nil
}

// CreateGeneration creates a new generation.
// TODO: you can't create a generation via the API! This needs to be removed.
func (s *Server) CreateGeneration(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err        error
		in         *api.Generation
		generation *models.Generation
	)

	in = &api.Generation{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate generation data")
	}

	if generation, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process generation data")
	}

	if err = s.store.CreateGeneration(ctx, generation); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	c.JSON(http.StatusCreated, api.NewGeneration(generation))
	return nil
}

// RetrieveGeneration returns a single generation by ID.
func (s *Server) RetrieveGeneration(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		out *models.Generation
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.store.RetrieveGeneration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	c.JSON(http.StatusOK, api.NewGeneration(out))
	return nil
}

// UpdateGeneration updates an existing generation.
// TODO: can you update a generation via the API? If not, this needs to be removed.
func (s *Server) UpdateGeneration(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         ulid.ULID
		in         *api.Generation
		generation *models.Generation
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.Generation{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate generation data")
	}

	if generation, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process generation data")
	}
	generation.ID = id

	if err = s.store.UpdateGeneration(ctx, generation); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	c.JSON(http.StatusOK, api.NewGeneration(generation))
	return nil
}

// DeleteGeneration deletes a generation by ID.
func (s *Server) DeleteGeneration(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteGeneration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	c.Status(http.StatusNoContent)
	return nil
}

//=============================================================================
// Generation Media Handlers
//=============================================================================

// TODO: generation media endpoints are intentionally deferred.
// Implement after v2 media endpoints land, using parent-relation helpers
// (same pattern as provider/models) to avoid duplicated list/retrieve wiring.
