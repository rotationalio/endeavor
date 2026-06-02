package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/ulid"
)

// ReviewFeedback is a helper function that exists outside of specific store
// implementations, but utilizes a store transaction to to feedback for a given
// generation and user that is associated with a review. If the review does not exist,
// it is created along with the feedback.
func ReviewFeedback(tx txn.Txn, feedback *models.Feedback) *HTTPError {
	var (
		err        error
		generation *models.Generation
		task       *models.RunTask
		review     *models.Review
	)

	// If the generation does not exist, then there is nothing to create feedback for.
	// NOTE: if the user doesn't exist, a foreign key error will be raised by the db.
	if generation, err = tx.RetrieveGeneration(feedback.GenerationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return &HTTPError{
				code:  http.StatusNotFound,
				reply: api.Error("generation not found"),
			}
		}
		return &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not retrieve generation"),
		}
	}

	// Add the experiment ID to the feedback if the generation is part of an experiment.
	feedback.ExperimentID = ulid.NullULID{ULID: generation.ExperimentID, Valid: !generation.ExperimentID.IsZero()}

	// Look up the run to see if the feedback is associated with a test case
	if task, err = tx.LookupRunTask(generation.ID); err != nil {
		if !errors.Is(err, errors.ErrNotFound) {
			return &HTTPError{
				err:   err,
				code:  http.StatusInternalServerError,
				reply: api.Error("could not retrieve run task"),
			}
		}
	}

	// If the feedback is associated with a run task, set the run ID and test case ID.
	if task != nil {
		feedback.RunID = ulid.NullULID{ULID: task.RunID, Valid: !task.RunID.IsZero()}
		feedback.TestCaseID = ulid.NullULID{ULID: task.TestCaseID, Valid: !task.TestCaseID.IsZero()}
	}

	// Lookup the review associated with the feedback (if any)
	// NOTE: reviews are only associated with experiments, not production tasks.
	if feedback.ExperimentID.Valid {
		if review, err = tx.LookupReview(feedback.ExperimentID.ULID, feedback.UserID); err != nil {
			if !errors.Is(err, errors.ErrNotFound) {
				return &HTTPError{
					err:   err,
					code:  http.StatusInternalServerError,
					reply: api.Error("could not retrieve review"),
				}
			}

			// If the review is not found, create a new review for the user and feedback
			review = &models.Review{
				ExperimentID: feedback.ExperimentID.ULID,
				UserID:       feedback.UserID,
				Status:       enum.ReviewStatusStarted,
				NextCase:     feedback.TestCaseID.ULID,
			}

			if err = tx.CreateReview(review); err != nil {
				return &HTTPError{
					err:   err,
					code:  http.StatusInternalServerError,
					reply: api.Error("could not create review"),
				}
			}
		}

		// Set the review ID on the feedback
		feedback.ReviewID = ulid.NullULID{ULID: review.ID, Valid: !review.ID.IsZero()}

		// Update the review counts for the review.
		if err = tx.UpdateReviewCounts(review.ID); err != nil {
			return &HTTPError{
				err:   err,
				code:  http.StatusInternalServerError,
				reply: api.Error("could not update review counts"),
			}
		}
	}

	if err = tx.CreateFeedback(feedback); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			return &HTTPError{
				code:  http.StatusConflict,
				reply: api.Error("feedback already exists"),
			}
		}

		return &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not create feedback"),
		}
	}

	return nil
}

func (s *Server) ListReviews(c *gin.Context) {
	var (
		err    error
		cursor *models.ReviewCursor
		in     *api.ReviewListQuery
		out    *api.ReviewList
	)
	ctx, _, spanEnd := newSpan(c, "api.listReviews")
	defer func() { spanEnd("listed reviews", err) }()

	if htmx.IsHTMXRequest(c) {
		err = ErrAPIOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrAPIOnly))
		return
	}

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

	if out, err = s.listReviews(ctx, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list reviews"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) ListExperimentReviews(c *gin.Context) {
	var (
		err    error
		cursor *models.ReviewCursor
		in     *api.ReviewListQuery
		out    *api.ReviewList
	)
	ctx, span, spanEnd := newSpan(c, "api.listExperimentReviews")
	defer func() { spanEnd("listed experiment reviews", err) }()

	// Parse the list query
	in = &api.ReviewListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse review list query"))
		return
	}

	// Note that if the user passes in an ?experimentID query parameter, it will be
	// overridden by the experiment ID from the URL parameters.
	if in.ExperimentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("experiment.id", in.ExperimentID)...)

	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if out, err = s.listReviews(ctx, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list reviews"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "components/reviews/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListUserReviews(c *gin.Context) {
	var (
		err    error
		cursor *models.ReviewCursor
		in     *api.ReviewListQuery
		out    *api.ReviewList
	)
	ctx, span, spanEnd := newSpan(c, "api.listUserReviews")
	defer func() { spanEnd("listed user reviews", err) }()

	// Parse the list query
	in = &api.ReviewListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse review list query"))
		return
	}

	if in.UserID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("user not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("user.id", in.UserID)...)

	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if out, err = s.listReviews(ctx, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list reviews"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "components/reviews/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) listReviews(ctx context.Context, cursor *models.ReviewCursor) (out *api.ReviewList, err error) {
	// Fetch the list of reviews from the store
	var page *models.ReviewPage
	if page, err = s.store.ListReviews(ctx, cursor); err != nil {
		return nil, err
	}

	if out, err = api.NewReviewList(page); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Server) CreateReview(c *gin.Context) {
	var (
		err    error
		in     *api.Review
		review *models.Review
		out    *api.Review
	)
	ctx, _, spanEnd := newSpan(c, "api.createReview")
	defer func() { spanEnd("created review", err) }()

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
	if err = s.store.CreateReview(ctx, review); err != nil {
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

// InviteReviewers is an HTMX endpoint designed to make it possible for users
// to send invitations to multiple reviewers for a single experiment at once.
func (s *Server) InviteReviewers(c *gin.Context) {
	var (
		err    error
		in     *api.InviteReviewers
		review *models.Review
		out    *api.Review
	)
	ctx, _, spanEnd := newSpan(c, "api.inviteReviewers")
	defer func() { spanEnd("invited reviewers", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	in = &api.InviteReviewers{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse invite reviewers request"))
		return
	}

	if len(in.Reviewers) == 0 {
		err = fmt.Errorf("at least one reviewer is required")
		c.JSON(http.StatusUnprocessableEntity, api.Error("at least one reviewer is required"))
		return
	}

	// Get the ID of the user who requested the review.
	requesterID, err := s.subjectFor(c, auth.SubjectUser)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get requester ID"))
		return
	}

	// Deduplicate reviewers from the request to ensure only one review invite is created per reviewer.
	seen := make(map[ulid.ULID]struct{}, len(in.Reviewers))
	deduped := make([]ulid.ULID, 0, len(in.Reviewers))
	for _, reviewerID := range in.Reviewers {
		if _, ok := seen[reviewerID]; !ok {
			seen[reviewerID] = struct{}{}
			deduped = append(deduped, reviewerID)
		}
	}

	results := make([]*api.Review, 0, len(deduped))
	for _, reviewerID := range deduped {
		reviewer := &api.Review{
			ExperimentID: in.ExperimentID,
			UserID:       reviewerID,
		}

		if err = reviewer.Validate(); err != nil {
			c.Error(err)
			c.JSON(http.StatusUnprocessableEntity, api.Error(err))
			return
		}

		if review, err = reviewer.Model(); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process invite reviewer request"))
			return
		}

		if err = s.store.CreateReview(ctx, review); err != nil {
			if errors.Is(err, errors.ErrAlreadyExists) {
				c.JSON(http.StatusConflict, api.Error("reviewer already invited"))
				return
			}

			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not create review"))
			return
		}

		// Create notification for requested reviewer(s) in the database.
		if nerr := s.createReviewNotification(ctx, requesterID, review); nerr != nil {
			log := logger.Tracing(c)
			log.ErrorAttrs(ctx, "could not create review request notification",
				slog.Any("err", nerr),
				slog.String("recipient_id", review.UserID.String()),
				slog.String("experiment_id", review.ExperimentID.String()),
			)
			c.Error(nerr)
		}

		if out, err = api.NewReview(review); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process create reviews request"))
			return
		}

		results = append(results, out)
	}

	htmx.TriggerCreateEvent(c, htmx.HTMXReview)
	c.JSON(http.StatusCreated, results)
}

// createReviewNotification is a helper function that creates a review request notification for a given review.
func (s *Server) createReviewNotification(ctx context.Context, requesterID ulid.ULID, review *models.Review) (err error) {
	if err = s.store.CreateNotification(ctx, &models.Notification{
		SenderID:    ulid.NullULID{ULID: requesterID, Valid: !requesterID.IsZero()},
		RecipientID: review.UserID,
		Type:        enum.NotificationTypeReviewRequest,
		Title:       enum.NotificationTitle(enum.NotificationReferenceExperiment, enum.NotificationTypeReviewRequest),
		Message:     enum.NotificationTypeReviewRequest.Message(),
		Reference:   enum.NullNotificationReference{NotificationReference: enum.NotificationReferenceExperiment, Valid: true},
		ReferenceID: ulid.NullULID{ULID: review.ExperimentID, Valid: !review.ExperimentID.IsZero()},
	}); err != nil {
		return err
	}
	return nil
}

func (s *Server) RetrieveReview(c *gin.Context) {
	var (
		err      error
		reviewID ulid.ULID
		review   *models.Review
		out      *api.Review
	)
	ctx, span, spanEnd := newSpan(c, "api.retrieveReview")
	defer func() { spanEnd("retrieved review", err) }()

	// Parse the review ID from the URL parameters
	if reviewID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("review not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("review.id", reviewID)...)

	// Get the review from the store
	if review, err = s.store.RetrieveReview(ctx, reviewID); err != nil {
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
	ctx, span, spanEnd := newSpan(c, "api.updateReview")
	defer func() { spanEnd("updated review", err) }()

	// Parse the review ID from the URL parameters
	if reviewID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("review not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("review.id", reviewID)...)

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
	if err = s.store.UpdateReview(ctx, review); err != nil {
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
	ctx, span, spanEnd := newSpan(c, "api.deleteReview")
	defer func() { spanEnd("deleted review", err) }()

	// Parse the review ID from the URL parameters
	if reviewID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("review not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("review.id", reviewID)...)

	// Delete the review from the store
	if err = s.store.DeleteReview(ctx, reviewID); err != nil {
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
	ctx, _, spanEnd := newSpan(c, "api.listFeedback")
	defer func() { spanEnd("listed feedback", err) }()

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
	if page, err = s.store.ListFeedback(ctx, in.ExperimentID, cursor); err != nil {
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

// ListEvaluations is an HTMX endpoint designed to display evaluation feedback
// for each reviewer. The data will also include reviewer comments and metric details.
func (s *Server) ListEvaluations(c *gin.Context) {
	var (
		err        error
		experiment *models.Experiment
		feedback   *models.FeedbackPage
		metrics    *models.MetricPage
		cursor     *models.ULIDCursor
		in         *api.FeedbackListQuery
		out        *api.EvaluationList
	)
	ctx, span, spanEnd := newSpan(c, "api.listEvaluations")
	defer func() { spanEnd("listed evaluations", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	in = &api.FeedbackListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse feedback list query"))
		return
	}

	if in.ExperimentID.IsZero() {
		c.JSON(http.StatusBadRequest, api.Error("missing experiment_id"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("experiment.id", in.ExperimentID)...)

	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if experiment, err = s.store.RetrieveExperiment(ctx, in.ExperimentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve experiment"))
		return
	}

	if metrics, err = s.store.ListMetrics(ctx, experiment.TaskID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics"))
		return
	}

	if feedback, err = s.store.ListEvaluations(ctx, in.ExperimentID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list evaluations"))
		return
	}

	if out, err = api.NewEvaluationList(feedback, metrics.Metrics); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process evaluations request"))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "studio/feedback/partials/list.html", data)
}

// ListEvaluationsSummary is an HTMX endpoint designed to provide a summary
// of feedback scores for all generations on an experiment.
func (s *Server) ListEvaluationsSummary(c *gin.Context) {
	var (
		err error
		in  *api.EvaluationSummaryQuery
		out *api.EvaluationSummaryList
	)
	ctx, span, spanEnd := newSpan(c, "api.listEvaluationsSummary")
	defer func() { spanEnd("listed evaluations summary", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	in = &api.EvaluationSummaryQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse evaluation summary query"))
		return
	}

	if in.ExperimentID.IsZero() {
		c.JSON(http.StatusBadRequest, api.Error("missing experiment_id"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("experiment.id", in.ExperimentID)...)

	// Set the experiment ID so that when a user selects an experiment
	// they will be able to navigate to the correct experiment pages.
	s.BindStudioSession(c, StudioViewExperiment(in.ExperimentID))

	var experiment *models.Experiment
	if experiment, out, _, err = s.evaluationSummaryForExperiment(ctx, in.ExperimentID, nil); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process evaluations summary request"))
		return
	}

	data := scene.New(c).WithAPIData(out)
	if page, listErr := s.store.ListExperiments(ctx, experiment.TaskID, nil); listErr == nil {
		data["CanCompare"] = len(page.Experiments) > 1
	}

	c.HTML(http.StatusOK, "studio/evaluations/partials/summary.html", data)
}

func (s *Server) CompareEvaluations(c *gin.Context) {
	var (
		err               error
		in                *api.EvaluationCompareQuery
		out               *api.EvaluationComparison
		experiment        *models.Experiment
		comparedTo        *models.Experiment
		experimentSummary *api.EvaluationSummaryList
		comparedSummary   *api.EvaluationSummaryList
		metrics           []*models.Metric
		page              *models.ExperimentPage
		list              *api.ExperimentList
	)
	ctx, span, spanEnd := newSpan(c, "api.compareEvaluations")
	defer func() { spanEnd("compared evaluations", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	in = &api.EvaluationCompareQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse evaluation compare query"))
		return
	}

	if in.ExperimentID.IsZero() {
		c.JSON(http.StatusBadRequest, api.Error("missing experiment_id"))
		return
	}

	experiment, experimentSummary, metrics, err = s.evaluationSummaryForExperiment(ctx, in.ExperimentID, nil)
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not compare evaluations"))
		return
	}

	if page, err = s.store.ListExperiments(ctx, experiment.TaskID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list experiments"))
		return
	}
	if list, err = api.NewExperimentList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiment list"))
		return
	}

	if in.CompareExperimentID.IsZero() || in.CompareExperimentID == in.ExperimentID {
		for _, taskExperiment := range page.Experiments {
			if taskExperiment != nil && taskExperiment.ID != in.ExperimentID {
				in.CompareExperimentID = taskExperiment.ID
				break
			}
		}
	}
	if in.CompareExperimentID.IsZero() {
		c.JSON(http.StatusBadRequest, api.Error("a second experiment is required to compare"))
		return
	}

	if comparedTo, err = s.store.RetrieveExperiment(ctx, in.CompareExperimentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve experiment"))
		return
	}
	if experiment.TaskID != comparedTo.TaskID {
		c.JSON(http.StatusBadRequest, api.Error("experiments must belong to the same task"))
		return
	}

	if _, comparedSummary, _, err = s.evaluationSummaryForExperiment(ctx, in.CompareExperimentID, metrics); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not compare evaluations"))
		return
	}

	experimentOut, err := api.NewExperiment(experiment)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiment"))
		return
	}
	comparedToOut, err := api.NewExperiment(comparedTo)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiment"))
		return
	}

	out = api.NewEvaluationComparison(experiment.TaskID, experimentOut, comparedToOut, list.Experiments, experimentSummary, comparedSummary)

	span.SetAttributes(teltrace.UlidAttrs("experiment.id", experiment.ID)...)
	span.SetAttributes(teltrace.UlidAttrs("compare_experiment.id", comparedTo.ID)...)

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "studio/evaluations/partials/compare.html", data)
}

// evaluationSummaryForExperiment loads summary table data for one experiment.
// taskMetrics may be nil; metrics are loaded from the experiment's task when nil.
func (s *Server) evaluationSummaryForExperiment(ctx context.Context, experimentID ulid.ULID, taskMetrics []*models.Metric) (experiment *models.Experiment, out *api.EvaluationSummaryList, metrics []*models.Metric, err error) {
	var (
		generations *models.GenerationPage
		summaries   []*models.EvaluationsSummary
	)

	if experiment, err = s.store.RetrieveExperiment(ctx, experimentID); err != nil {
		return nil, nil, nil, err
	}

	metrics = taskMetrics
	if metrics == nil {
		var page *models.MetricPage
		if page, err = s.store.ListMetrics(ctx, experiment.TaskID, nil); err != nil {
			return nil, nil, nil, err
		}
		metrics = page.Metrics
	}

	if generations, err = s.store.ListGenerations(ctx, experimentID, nil); err != nil {
		return nil, nil, nil, err
	}

	if summaries, err = s.store.ListEvaluationsSummary(ctx, experimentID); err != nil {
		return nil, nil, nil, err
	}

	out, err = api.NewEvaluationSummaryList(summaries, metrics, generations.Generations)
	if err != nil {
		return nil, nil, nil, err
	}

	return experiment, out, metrics, nil
}

func (s *Server) CreateFeedback(c *gin.Context) {
	var (
		err      error
		in       *api.Feedback
		feedback *models.Feedback
		out      *api.Feedback
		tx       txn.Txn
	)
	ctx, _, spanEnd := newSpan(c, "api.createFeedback")
	defer func() { spanEnd("created feedback", err) }()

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

	// Begin a database transaction for the feedback creation as the business logic
	// requires multiple database operations.
	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create feedback"))
		return
	}
	defer tx.Rollback()

	// Create the feedback and review, associated with all related objects.
	if httpErr := ReviewFeedback(tx, feedback); httpErr != nil {
		if httpErr.err != nil {
			c.Error(httpErr.err)
		}
		c.JSON(httpErr.code, httpErr.reply)
		return
	}

	if err = tx.Commit(); err != nil {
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
	ctx, span, spanEnd := newSpan(c, "api.retrieveFeedback")
	defer func() { spanEnd("retrieved feedback", err) }()

	// Parse the feedback ID from the URL parameters
	if feedbackID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("feedback not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("feedback.id", feedbackID)...)

	// Get the feedback from the store
	if feedback, err = s.store.RetrieveFeedback(ctx, feedbackID); err != nil {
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
		tx         txn.Txn
		feedback   *models.Feedback
		out        *api.Feedback
	)
	ctx, span, spanEnd := newSpan(c, "api.updateFeedback")
	defer func() { spanEnd("updated feedback", err) }()

	// Parse the feedback ID from the URL parameters
	if feedbackID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("feedback not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("feedback.id", feedbackID)...)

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

	// Begin a database transaction for the feedback creation as the business logic
	// requires multiple database operations.
	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update feedback"))
		return
	}
	defer tx.Rollback()

	// Update the feedback in the store.
	if err = tx.UpdateFeedback(feedback); err != nil {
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

	// Fetch the newly updated feedback from the store
	if feedback, err = tx.RetrieveFeedback(feedbackID); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update feedback"))
		return
	}

	// Update the review counts for the review.
	if feedback.ReviewID.Valid {
		if err = tx.UpdateReviewCounts(feedback.ReviewID.ULID); err != nil {
			c.Error(err)
			return
		}
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update feedback"))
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
		tx         txn.Txn
		feedback   *models.Feedback
		feedbackID ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.deleteFeedback")
	defer func() { spanEnd("deleted feedback", err) }()

	// Parse the feedback ID from the URL parameters
	if feedbackID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("feedback not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("feedback.id", feedbackID)...)

	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete feedback"))
		return
	}
	defer tx.Rollback()

	// Get the feedback from the store to update the review counts
	if feedback, err = tx.RetrieveFeedback(feedbackID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("feedback not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve feedback"))
		return
	}

	// Delete the feedback from the store
	if err = tx.DeleteFeedback(feedbackID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("feedback not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete feedback"))
		return
	}

	// Update the review counts for the review.
	if feedback.ReviewID.Valid {
		if err = tx.UpdateReviewCounts(feedback.ReviewID.ULID); err != nil {
			c.Error(err)
			return
		}
	}

	if err = tx.Commit(); err != nil {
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
