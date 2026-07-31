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
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation Handlers
//=============================================================================

// ListGenerations returns a paginated list of generations.
func (s *Server) ListGenerations(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err error
		in  *api.GenerationListQuery
		out []*models.Generation
	)

	in = &api.GenerationListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not validate generation list query")
	}

	if out, err = s.store.ListGenerations(ctx, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	c.JSON(http.StatusOK, api.NewGenerationList(out, in))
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

//=============================================================================
// Generation Comment Handlers
//=============================================================================

// ListGenerationComments returns a paginated list of comments for a generation.
func (s *Server) ListGenerationComments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		generationID ulid.ULID
		comments     []*models.Comment
		out          *api.CommentList
	)

	if generationID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in := &api.CommentListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse comment list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not validate comment list query")
	}

	filter := in.Filter(DefaultListOrder).Where("object_id", filter.Eq, generationID)
	if comments, err = s.store.ListComments(ctx, filter); err != nil {
		return s.ReplyStoreError(err, resource.Comment)
	}

	out = api.NewCommentList(comments, &in.PageQuery)
	data := scene.New(c).WithAPIData(out)
	data["Title"] = "Comments"

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "components/comments/list.html",
		HTMLData: data,
	})
	return nil
}

// CreateGenerationComment creates a new comment for a generation.
func (s *Server) CreateGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		userID       ulid.ULID
		claims       *auth.Claims
		subjectType  auth.SubjectType
		generationID ulid.ULID
		comment      *models.Comment
	)

	if generationID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Get the authentication claims to determine the user identity.
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Get the user ID from the claims. If no ID is specified or the subject type is not a user (e.g. an API Key) then return an unauthorized error.
	if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	in := &api.Comment{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse comment data")
	}

	in.User = &api.User{
		DTO: api.DTO{
			ID: userID,
		},
	}
	in.ObjectID = generationID
	in.ObjectType = enum.ContentTypeGeneration
	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate comment data")
	}

	if comment, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process comment data")
	}

	if err = s.store.CreateComment(ctx, comment); err != nil {
		return s.ReplyStoreError(err, resource.Comment)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.Comment)
		return nil
	}

	c.JSON(http.StatusCreated, api.NewComment(comment))
	return nil
}

func (s *Server) UpdateGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err       error
		commentID ulid.ULID
		comment   *models.Comment
	)

	if commentID, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	if comment, err = s.store.RetrieveComment(ctx, commentID); err != nil {
		return s.ReplyStoreError(err, resource.Comment)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, resource.Comment)
		return nil
	}

	c.JSON(http.StatusOK, api.NewComment(comment))
	return nil
}

// DeleteGenerationComment deletes a comment for a generation.
func (s *Server) DeleteGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err       error
		commentID ulid.ULID
	)

	if commentID, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	if err = s.store.DeleteComment(ctx, commentID); err != nil {
		return s.ReplyStoreError(err, resource.Comment)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerDeleteEvent(c, resource.Comment)
		return nil
	}

	c.Status(http.StatusNoContent)
	return nil
}
