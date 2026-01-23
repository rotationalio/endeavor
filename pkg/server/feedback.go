package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListReviews(c *gin.Context) {
	var (
		err    error
		page   *models.ReviewPage
		cursor *models.ULIDCursor
		in     *api.ReviewListQuery
		out    *api.ReviewList
	)

	// Parse the list query
	in = &api.ReviewListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse review list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of reviews from the store
	// TODO: allow filtering by experiment ID and user ID
	if page, err = s.store.ListReviews(c.Request.Context(), in.ExperimentID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list reviews"))
		return
	}

	if out, err = api.NewReviewList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process reviews list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "partials/reviews/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateReview(c *gin.Context) {
	var (
		err    error
		in     *api.Review
		review *models.Review
		out    *api.Review
	)

	// Bind the request body to the experiment model.
	in = &api.Review{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse create review request"))
		return
	}

	// NOTE: other users can create review requests, which will create a review for
	// that user, therefore we do not enforce that the user ID matches the authenticated
	// user. However, if the user ID is not set, default to the authenticated user.
	if in.UserID.IsZero() {
		if in.UserID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
			c.Error(err)
			if errors.Is(err, errors.ErrWrongSubjectType) {
				c.JSON(http.StatusBadRequest, api.Error("only users can create reviews for themselves; set user ID on review or authenticate as a user"))
				return
			}

			c.JSON(http.StatusForbidden, api.Error("authentication and authorization failed"))
			return
		}
	}

	// Validate the review request.
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if review, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process create review request"))
		return
	}

	// Create the review in the store.
	if err = s.store.CreateReview(c.Request.Context(), review); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("review already exists"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create review"))
		return
	}

	if out, err = api.NewReview(review); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process create review request"))
		return
	}

	if htmx.TriggerCreateEvent(c, htmx.HTMXReview) {
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (s *Server) RetrieveReview(c *gin.Context) {
	var (
		err      error
		reviewID ulid.ULID
		review   *models.Review
		out      *api.Review
	)

	// Parse the review ID from the URL parameters
	if reviewID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("review not found"))
		return
	}

	// Get the review from the store
	if review, err = s.store.RetrieveReview(c.Request.Context(), reviewID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("review not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve review"))
		return
	}

	if out, err = api.NewReview(review); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process review request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "partials/reviews/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateReview(c *gin.Context) {
	var (
		err      error
		reviewID ulid.ULID
		in       *api.Review
		review   *models.Review
		out      *api.Review
	)

	// Parse the review ID from the URL parameters
	if reviewID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("review not found"))
		return
	}

	// Bind the request body to the review model.
	in = &api.Review{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse update review request"))
		return
	}

	// Validate the review update request.
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Set the ID from the URL parameter
	in.ID = reviewID

	if review, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process update review request"))
		return
	}

	// Update the review in the store.
	if err = s.store.UpdateReview(c.Request.Context(), review); err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("review not found"))
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("could not update review, changes conflict with an existing review"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not update review"))
		}
		return
	}

	if out, err = api.NewReview(review); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process update review request"))
		return
	}

	if htmx.TriggerUpdateEvent(c, htmx.HTMXReview) {
		return
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteReview(c *gin.Context) {
	var (
		err      error
		reviewID ulid.ULID
	)

	// Parse the review ID from the URL parameters
	if reviewID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("review not found"))
		return
	}

	// Delete the review from the store
	if err = s.store.DeleteReview(c.Request.Context(), reviewID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("review not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete review"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXReview) {
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

func (s *Server) ListFeedback(c *gin.Context) {
	var (
		err    error
		page   *models.FeedbackPage
		cursor *models.ULIDCursor
		in     *api.FeedbackListQuery
		out    *api.FeedbackList
	)

	// Parse the list query
	in = &api.FeedbackListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse feedback list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of feedback from the store
	// TODO: allow filtering by experiment ID, generation ID, and user ID
	if page, err = s.store.ListFeedback(c.Request.Context(), in.ExperimentID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list feedback"))
		return
	}

	if out, err = api.NewFeedbackList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process feedback list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "partials/feedback/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateFeedback(c *gin.Context) {
	var (
		err      error
		in       *api.Feedback
		feedback *models.Feedback
		out      *api.Feedback
	)

	// Bind the request body to the feedback model.
	in = &api.Feedback{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse create feedback request"))
		return
	}

	// NOTE: only a user can create feedback for themselves!
	// NOTE: this overrides any user ID set in the request body.
	// TODO: allow API keys to be assigned to users
	if in.UserID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		c.Error(err)
		if errors.Is(err, errors.ErrWrongSubjectType) {
			c.JSON(http.StatusBadRequest, api.Error("only users can create feedback for themselves; authenticate as a user"))
			return
		}

		c.JSON(http.StatusForbidden, api.Error("authentication and authorization failed"))
		return
	}

	// Validate the feedback request.
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if feedback, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process create feedback request"))
		return
	}

	// Create the feedback in the store.
	if err = s.store.CreateFeedback(c.Request.Context(), feedback); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("feedback already exists"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create feedback"))
		return
	}

	if out, err = api.NewFeedback(feedback); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process create feedback request"))
		return
	}

	if htmx.TriggerCreateEvent(c, htmx.HTMXFeedback) {
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (s *Server) RetrieveFeedback(c *gin.Context) {
	var (
		err        error
		feedbackID ulid.ULID
		feedback   *models.Feedback
		out        *api.Feedback
	)

	// Parse the feedback ID from the URL parameters
	if feedbackID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("feedback not found"))
		return
	}

	// Get the feedback from the store
	if feedback, err = s.store.RetrieveFeedback(c.Request.Context(), feedbackID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("feedback not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve feedback"))
		return
	}

	if out, err = api.NewFeedback(feedback); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process feedback request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "partials/feedback/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateFeedback(c *gin.Context) {
	var (
		err        error
		feedbackID ulid.ULID
		in         *api.Feedback
		feedback   *models.Feedback
		out        *api.Feedback
	)

	// Parse the feedback ID from the URL parameters
	if feedbackID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("feedback not found"))
		return
	}

	// Bind the request body to the feedback model.
	in = &api.Feedback{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse update feedback request"))
		return
	}

	// NOTE: only a user can update feedback for themselves!
	// NOTE: this overrides any user ID set in the request body.
	// TODO: allow API keys to be assigned to users
	if in.UserID, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		c.Error(err)
		if errors.Is(err, errors.ErrWrongSubjectType) {
			c.JSON(http.StatusBadRequest, api.Error("only users can update feedback for themselves; authenticate as a user"))
			return
		}

		c.JSON(http.StatusForbidden, api.Error("authentication and authorization failed"))
		return
	}

	// Validate the feedback update request.
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Set the ID from the URL parameter
	in.ID = feedbackID

	if feedback, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process update feedback request"))
		return
	}

	// Update the feedback in the store.
	if err = s.store.UpdateFeedback(c.Request.Context(), feedback); err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("feedback not found"))
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("could not update feedback, changes conflict with an existing feedback"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not update feedback"))
		}
		return
	}

	if out, err = api.NewFeedback(feedback); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process update feedback request"))
		return
	}

	if htmx.TriggerUpdateEvent(c, htmx.HTMXFeedback) {
		return
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteFeedback(c *gin.Context) {
	var (
		err        error
		feedbackID ulid.ULID
	)

	// Parse the feedback ID from the URL parameters
	if feedbackID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("feedback not found"))
		return
	}

	// Delete the feedback from the store
	if err = s.store.DeleteFeedback(c.Request.Context(), feedbackID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("feedback not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete feedback"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXFeedback) {
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
