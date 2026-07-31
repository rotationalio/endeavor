package server

// JSON-only APIv2 generation routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation Handlers
//=============================================================================

// ListGenerations returns a paginated list of generations.
func (s *Server) ListGenerations(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err         error
		in          *api.GenerationListQuery
		generations []*models.Generation
		out         *api.GenerationList
	)

	in = &api.GenerationListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not validate generation list query")
	}

	if generations, err = s.store.ListGenerations(ctx, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	out = api.NewGenerationList(generations, in)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/generations/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// ListTaskGenerations returns a paginated list of production generations for a task and
// excludes any generations associated with the task that are related to an experiment.
func (s *Server) ListTaskGenerations(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		in          *api.GenerationListQuery
		taskID      any
		generations []*models.Generation
		out         *api.GenerationList
	)

	in = &api.GenerationListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not validate generation list query")
	}

	// No experiment ID filtering is supported for task generations.
	if !in.ExperimentID.IsZero() {
		return api.Error(http.StatusBadRequest, errors.ValidationError(nil, errors.IncorrectField("experiment_id", "cannot filter by experiment_id for task generations")), "experiment_id is not supported for task generations")
	}

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if generations, err = s.store.ListGenerationsForTask(ctx, taskID, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	out = api.NewGenerationList(generations, in)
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
		err        error
		id         ulid.ULID
		generation *models.Generation
		out        *api.Generation
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if generation, err = s.store.RetrieveGeneration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	out = api.NewGeneration(generation)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/generations/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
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

//=============================================================================
// Generation Comment Handlers
//=============================================================================

// ListGenerationComments returns a paginated list of comments for a generation.
func (s *Server) ListGenerationComments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return s.listComments(func(ctx context.Context, c *gin.Context) (objectID ulid.ULID, objectType enum.ContentType, herr *errors.HTTPError) {
		if objectID, herr = ParseULID(c, "id"); herr != nil {
			return
		}
		return objectID, enum.ContentTypeGeneration, nil
	})(ctx, c)
}

// CreateGenerationComment creates a new comment for a generation.
func (s *Server) CreateGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return s.createComment(func(ctx context.Context, c *gin.Context) (objectID ulid.ULID, objectType enum.ContentType, herr *errors.HTTPError) {
		if objectID, herr = ParseULID(c, "id"); herr != nil {
			return
		}
		return objectID, enum.ContentTypeGeneration, nil
	})(ctx, c)
}

func (s *Server) UpdateGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var id ulid.ULID
	if id, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	return s.updateComment(id)(ctx, c)
}

// DeleteGenerationComment deletes a comment for a generation.
func (s *Server) DeleteGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var id ulid.ULID
	if id, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	return s.deleteComment(id)(ctx, c)
}
