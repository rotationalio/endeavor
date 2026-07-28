package server

// JSON-only APIv2 generation routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/scene"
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

// ListTaskGenerations returns a paginated list of production generations for a task.
func (s *Server) ListTaskGenerations(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	// var (
	// 	out *api.GenerationList
	// )

	out := &api.GenerationList{}
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/generations.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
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
