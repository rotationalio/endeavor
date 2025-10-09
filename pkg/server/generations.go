package server

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListGenerations(c *gin.Context) {
	var (
		err          error
		in           *api.GenerationListQuery
		experimentID ulid.ULID
		cursor       *models.ULIDCursor
		page         *models.GenerationPage
		out          *api.GenerationList
	)

	// Parse the experiment ID from the URL parameters
	if experimentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment run not found"))
		return
	}

	// Parse the URL parameters from the input request
	in = &api.GenerationListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse model result list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of model results from the store
	// TODO: need to be able to filter generations by the experiment ID.
	if page, err = s.store.ListGenerations(c.Request.Context(), experimentID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list model results"))
		return
	}

	// Convert the model result page to an API response
	if out, err = api.NewGenerationList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model result list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/generations/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) GetGeneration(c *gin.Context) {
	var (
		err        error
		id         ulid.ULID
		generation *models.Generation
		out        *api.Generation
	)

	// Parse the generation ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Fetch the generation from the store
	if generation, err = s.store.RetrieveGeneration(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get generation"))
		return
	}

	if out, err = api.NewGeneration(generation); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/generations/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateGeneration(c *gin.Context) {
	var (
		err        error
		id         ulid.ULID
		in         *api.Generation
		out        *api.Generation
		generation *models.Generation
	)

	// Parse the generation ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Bind the request body to the generation input
	in = &api.Generation{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generation data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the generation input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API type to the database model
	if generation, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert generation data"))
		return
	}

	// Update the generation in the store
	if err = s.store.UpdateGeneration(c.Request.Context(), generation); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update generation"))
		return
	}

	// Convert the generation back to the API type
	if out, err = api.NewGeneration(generation); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated generation"))
		return
	}

	c.JSON(http.StatusOK, out)
}

// GenerationFeedback is a front-end only handler that serves the generation
// 'feedback' view. It renders the metrics as HTML controls inside of a form,
// including setting the values of the feedback from the currently logged in
// user. If the request is not an HTMX request then a Not Acceptable response
// is returned.
func (s *Server) GenerationFeedback(c *gin.Context) {
	if !htmx.IsHTMXRequest(c) {
		c.JSON(http.StatusNotAcceptable, api.Error("only HTMX requests are accepted"))
		return
	}

	var (
		err          error
		tx           txn.Txn
		generationID ulid.ULID
		user         *models.User
		generation   *models.Generation
		experiment   *models.Experiment
		metrics      *models.MetricPage
		feedback     *models.Feedback
		out          *api.MetricList
	)

	// Parse the generation ID from the URL parameters
	if generationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Open a read-only transaction to perform database interactions
	// TODO: we need foreign-key indexes in Honu to optimize this query
	ctx := c.Request.Context()
	if tx, err = s.store.Begin(ctx, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not handle generation feedback request"))
		return
	}
	defer tx.Rollback()

	if generation, err = tx.RetrieveGeneration(generationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get generation"))
		return
	}

	// Fetch the experiment to get the task ID ...
	// TODO: we need to be able to join on these fields!
	if experiment, err = tx.RetrieveExperiment(generation.ExperimentID); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics for generation"))
		return
	}

	// Fetch the list of metrics for the specified task
	if metrics, err = tx.ListMetrics(experiment.TaskID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics for generation"))
		return
	}

	// Only return the "feedback" metrics
	metrics.Metrics = slices.DeleteFunc(metrics.Metrics, func(metric *models.Metric) bool {
		// Delete from slice if it is a "computed" metric
		return metric.Type >= enum.MetricTypeComputed
	})

	// Convert the metric page to an API response
	if out, err = api.NewMetricList(metrics); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation metrics request"))
		return
	}

	// Create the cached user record if it does not exist
	if user, err = s.getOrCreateUser(c, tx); err != nil {
		c.Error(fmt.Errorf("could not identify user for generation metrics request: %w", err))
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation metrics request"))
		return
	}

	// Fetch the feedback for this user and generation
	if feedback, err = tx.GenerationFeedback(generationID, user.ID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Create a new feedback object if one does not exist
			feedback = &models.Feedback{
				GenerationID: generationID,
				UserID:       user.ID,
				ExperimentID: ulid.NullULID{ULID: generation.ExperimentID, Valid: true},
				Scores:       make(models.Scores),
			}

			if err = tx.CreateFeedback(feedback); err != nil {
				c.Error(err)
				c.JSON(http.StatusInternalServerError, api.Error("could not create user feedback for generation"))
				return
			}

		} else {
			c.Error(fmt.Errorf("could not retrieve user feedback for generation: %w", err))
			c.JSON(http.StatusInternalServerError, api.Error("could not process generation metrics request"))
			return
		}
	}

	// Associate the feedback scores with the metrics
	if len(feedback.Scores) > 0 {
		for _, metric := range out.Metrics {
			if score, ok := feedback.Scores[metric.ID]; ok {
				metric.Value = &score
			}
		}
	}

	// Provide enough context that the form can successfully submit the feedback
	data := scene.New(c).WithAPIData(out)
	data["FeedbackID"] = feedback.ID
	data["GenerationID"] = generation.ID
	data["UserID"] = user.ID

	tx.Commit()
	c.HTML(http.StatusOK, "partials/generations/feedback.html", data)
}

// GenerationTextStats is a front-end only handler that serves the generation
// 'text stats' view. It renders the metrics as HTML controls inside of a
// form, including setting the values of the feedback from the currently logged
// in user. If the request is not an HTMX request then a Not Acceptable response
// is returned.
func (s *Server) GenerationTextStats(c *gin.Context) {
	if !htmx.IsHTMXRequest(c) {
		c.JSON(http.StatusNotAcceptable, api.Error("only HTMX requests are accepted"))
		return
	}

	var (
		err          error
		tx           txn.Txn
		generationID ulid.ULID
		generation   *models.Generation
		experiment   *models.Experiment
		metrics      *models.MetricPage
		out          *api.MetricList
	)

	// Parse the generation ID from the URL parameters
	if generationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Open a read-only transaction to perform database interactions
	// TODO: we need foreign-key indexes in Honu to optimize this query
	ctx := c.Request.Context()
	if tx, err = s.store.Begin(ctx, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not handle generation metrics request"))
		return
	}
	defer tx.Rollback()

	if generation, err = tx.RetrieveGeneration(generationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get generation"))
		return
	}

	// Fetch the experiment to get the task ID ...
	// TODO: we need to be able to join on these fields!
	if experiment, err = tx.RetrieveExperiment(generation.ExperimentID); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics for generation"))
		return
	}

	// Fetch the list of metrics for the specified task
	if metrics, err = tx.ListMetrics(experiment.TaskID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics for generation"))
		return
	}

	// Only return the "computed" metrics
	metrics.Metrics = slices.DeleteFunc(metrics.Metrics, func(metric *models.Metric) bool {
		// Delete from slice if it is a "feedback" metric
		return metric.Type < enum.MetricTypeComputed
	})

	// Convert the metric page to an API response
	if out, err = api.NewMetricList(metrics); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation metrics request"))
		return
	}

	// Associate the generation metric scores with the metrics
	if len(generation.Scores) > 0 {
		for _, metric := range out.Metrics {
			if score, ok := generation.Scores[metric.ID]; ok {
				metric.Value = &score
			}
		}
	}

	// Build context
	data := scene.New(c).WithAPIData(out)

	tx.Commit()
	c.HTML(http.StatusOK, "partials/generations/textstats.html", data)
}

// ListGenerationComments lists all review notes/comments associated with a specific
// generation. Note that this is a bit redundant with the GetGeneration endpoint since
// the comments are included with the generation, however, this endpoint makes it easy
// to refresh the comments only for HTMX requests. As a result, this is only available
// as an HTMX endpoint and will return a Not Acceptable response for non-HTMX requests.
func (s *Server) ListGenerationComments(c *gin.Context) {
	if !htmx.IsHTMXRequest(c) {
		c.JSON(http.StatusNotAcceptable, api.Error("only HTMX requests are accepted"))
		return
	}

	var (
		err          error
		generationID ulid.ULID
		generation   *models.Generation
		out          *api.Generation
		page         *models.CommentPage
		tx           txn.Txn
		users        map[ulid.ULID]*models.User
	)

	// Parse the generation ID from the URL parameters
	if generationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Start a read-only transaction
	ctx := c.Request.Context()
	if tx, err = s.store.Begin(ctx, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not handle generation comments request"))
		return
	}
	defer tx.Rollback()

	// Fetch the generation from the store
	// TODO: this will not work as expected, we need to retrieve the generation comments.
	if generation, err = tx.RetrieveGeneration(generationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get generation"))
		return
	}

	// Retrieve the comments for the generation
	if page, err = tx.ListGenerationComments(generation.ID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list generation comments"))
		return
	}

	// Add user info to the comments
	users = make(map[ulid.ULID]*models.User)
	for _, comment := range page.Comments {
		if _, ok := users[comment.UserID]; !ok {
			var user *models.User
			if user, err = tx.RetrieveUser(comment.UserID); err != nil {
				// Ignore not found errors
				if errors.Is(err, errors.ErrNotFound) {
					continue
				}

				c.Error(err)
				c.JSON(http.StatusInternalServerError, api.Error("could not list generation comments"))
				return
			}

			users[comment.UserID] = user
		}

		comment.SetUser(users[comment.UserID])
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not handle generation comments request"))
		return
	}

	if out, err = api.NewGeneration(generation); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation request"))
		return
	}

	if out.Comments, err = api.NewComments(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation comments"))
		return
	}

	c.HTML(http.StatusOK, "partials/comments/list.html", scene.New(c).WithAPIData(out))
}

// CreateGenerationComment allows users to add review notes/comments to a generation in order
// to assist with the qualitative evaluation of experiment performance.
func (s *Server) CreateGenerationComment(c *gin.Context) {
	var (
		err          error
		generationID ulid.ULID
		in           *api.Comment
		comment      *models.Comment
		out          api.Comment
	)

	// Parse the generation ID from the URL parameters
	if generationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Bind the request body to the comment input
	in = &api.Comment{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse comment data"))
		return
	}

	// Validate the comment input
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Ensure the user ID is set from the claims and not the request body
	in.User = &api.User{}
	if in.User.ID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		c.Error(err)
		if errors.Is(err, errors.ErrWrongSubjectType) {
			c.JSON(http.StatusBadRequest, api.Error("only users can submit generation comments; authenticate as a user"))
			return
		}

		c.JSON(http.StatusForbidden, api.Error("authentication and authorization failed"))
		return
	}

	// Begin a database transaction to fetch the comment and update it
	comment = in.Model()
	if err = s.store.CreateGenerationComment(c.Request.Context(), generationID, comment); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("generation not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not add comment to generation"))
		return
	}

	// If this is an HTMX request, then trigger an event
	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, htmx.HTMXComment)
	}

	if out, err = api.NewComment(comment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process new comment"))
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (s *Server) UpdateGenerationComment(c *gin.Context) {
	var (
		err          error
		generationID ulid.ULID
		commentID    ulid.ULID
		in           *api.Comment
		comment      *models.Comment
		out          api.Comment
	)

	// Parse the generation ID from the URL parameters
	if generationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Parse the comment ID from the URL parameters
	if commentID, err = ulid.Parse(c.Param("commentID")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("comment not found"))
		return
	}

	// Bind the request body to the comment input
	in = &api.Comment{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse comment data"))
		return
	}

	// Validate the request body
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Set the ID on the model to ensure it matches the URL parameter
	in.ID = commentID

	// Update the comment in the database
	comment = in.Model()
	if err = s.store.UpdateGenerationComment(c.Request.Context(), generationID, comment); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("comment or generation not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update comment on generation"))
		return
	}

	// If this is an HTMX request, then trigger an event
	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, htmx.HTMXComment)
	}

	if out, err = api.NewComment(comment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated comment"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteGenerationComment(c *gin.Context) {
	var (
		err          error
		generationID ulid.ULID
		commentID    ulid.ULID
		tx           txn.Txn
		comment      *models.Comment
	)

	ctx := c.Request.Context()

	// Parse the generation ID from the URL parameters
	if generationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Parse the comment ID from the URL parameters
	if commentID, err = ulid.Parse(c.Param("commentID")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("comment not found"))
		return
	}

	// Users can only delete their own comments
	var userID ulid.ULID
	if userID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		c.Error(err)
		if errors.Is(err, errors.ErrWrongSubjectType) {
			c.JSON(http.StatusBadRequest, api.Error("only users can delete generation comments; authenticate as a user"))
			return
		}

		c.JSON(http.StatusForbidden, api.Error("authentication and authorization failed"))
		return
	}

	// Start a read-write transaction
	if tx, err = s.store.Begin(ctx, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete comment on generation"))
		return
	}
	defer tx.Rollback()

	// Retrieve the comment to ensure it belongs to the user
	if comment, err = tx.RetrieveGenerationComment(commentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("comment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete comment on generation"))
		return
	}

	if userID.Compare(comment.UserID) != 0 {
		c.JSON(http.StatusForbidden, api.Error("operation not allowed"))
		return
	}

	// Delete the comment from the database
	if err = tx.DeleteGenerationComment(generationID, commentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("comment or generation not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete comment on generation"))
		return
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete comment on generation"))
		return
	}

	// Trigger an HTMX event if this is an HTMX request
	if htmx.IsHTMXRequest(c) {
		htmx.TriggerDeleteEvent(c, htmx.HTMXComment)
	}

	c.Status(http.StatusNoContent)
}
