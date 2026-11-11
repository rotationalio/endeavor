package server

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// ListExperimentReviews lists reviewer assignments and their read-only progress.
func (s *Server) ListExperimentReviews(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		experimentID ulid.ULID
		query        *api.ReviewListQuery
		reviews      []*api.Review
		out          *api.ReviewList
	)

	if experimentID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	query = &api.ReviewListQuery{}
	if err = c.ShouldBindQuery(query); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse review list query")
	}
	if err = query.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "invalid review list query")
	}
	query.ExperimentID = experimentID

	if reviews, err = s.reviewViews(ctx, experimentID); err != nil {
		return s.ReplyStoreError(err, resource.Review)
	}
	out = api.NewReviewList(reviews, query)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "components/reviews/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// ListReviewers returns users who have not yet been invited to the experiment.
func (s *Server) ListReviewers(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		experimentID ulid.ULID
		reviewCur    tidal.Cursor[*models.Review]
		reviews      []*models.Review
		userCur      tidal.Cursor[*models.User]
		users        []*models.User
		out          *api.UserList
	)

	if experimentID, err = ulid.Parse(c.Query("experiment_id")); err != nil {
		return api.Error(http.StatusBadRequest, err, "invalid experiment_id")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		if _, err = tx.RetrieveExperiment(experimentID); err != nil {
			return err
		}

		if reviewCur, err = tx.ListReviews(filter.Where("experiment_id", filter.Eq, experimentID)); err != nil {
			return err
		}
		if reviews, err = reviewCur.List(); err != nil {
			reviewCur.CloseRows()
			return err
		}
		reviewCur.CloseRows()

		if userCur, err = tx.ListUsers(filter.New()); err != nil {
			return err
		}
		if users, err = userCur.List(); err != nil {
			userCur.CloseRows()
			return err
		}
		userCur.CloseRows()

		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	invited := make(map[ulid.ULID]struct{}, len(reviews))
	for _, review := range reviews {
		invited[review.UserID] = struct{}{}
	}

	eligible := make([]*models.User, 0, len(users))
	for _, user := range users {
		if _, ok := invited[user.ID]; !ok {
			eligible = append(eligible, user)
		}
	}

	userQuery := &api.UserListQuery{}
	out = api.NewUserList(eligible, &userQuery.PageQuery)
	data := scene.New(c).WithAPIData(out)
	data["UserList"] = out
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/reviewers.html",
		HTMLData: data,
	})
	return nil
}

// InviteReviewers creates review assignments for the requested users.
func (s *Server) InviteReviewers(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err           error
		in            *api.InviteReviewers
		userID        ulid.ULID
		inviteCompass bool
	)

	if userID, herr = userFromClaims(c); herr != nil {
		return herr
	}

	in = &api.InviteReviewers{}
	if err = c.ShouldBindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse invite reviewers request")
	}
	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate invite reviewers request")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		var experiment *models.Experiment
		if experiment, err = tx.RetrieveExperiment(in.ExperimentID); err != nil {
			return err
		}

		seen := make(map[ulid.ULID]struct{}, len(in.Reviewers))
		for _, reviewerID := range in.Reviewers {
			if _, ok := seen[reviewerID]; ok {
				continue
			}
			seen[reviewerID] = struct{}{}

			var reviewer *models.User
			if reviewer, err = tx.RetrieveUser(sql.Named("id", reviewerID)); err != nil {
				return err
			}
			if reviewer.Email == compass.JudgeUserEmail {
				inviteCompass = true
			}

			if _, err = tx.CreateReview(&models.Review{
				ExperimentID: in.ExperimentID,
				UserID:       reviewerID,
				Status:       enum.ReviewStatusInvited,
			}); err != nil {
				return err
			}

			if _, err = tx.CreateNotification(&models.Notification{
				SenderID:    ulid.NullULID{ULID: userID, Valid: true},
				RecipientID: reviewerID,
				Type:        enum.NotificationTypeReviewRequest,
				Title:       enum.NotificationTypeReviewRequest.TitleCase(),
				Message:     fmt.Sprintf("You have been invited to review experiment %q.", experiment.Name),
				ReferenceType: enum.NullNotificationReference{
					NotificationReference: enum.NotificationReferenceExperiment,
					Valid:                 true,
				},
				ReferenceID: ulid.NullULID{ULID: experiment.ID, Valid: true},
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Review)
	}

	// Inviting the Compass user starts its review of the experiment.
	if inviteCompass {
		s.startJudge(in.ExperimentID)
	}

	if htmx.TriggerCreateEvent(c, resource.Review) {
		return nil
	}
	c.Status(http.StatusCreated)
	return nil
}

// DeleteReviewModal renders the generic delete confirmation for a review.
func (s *Server) DeleteReviewModal(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		id     ulid.ULID
		review *models.Review
		user   *models.User
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		if review, err = tx.RetrieveReview(id); err != nil {
			return err
		}
		if user, err = tx.RetrieveUser(sql.Named("id", review.UserID)); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Review)
	}

	name := review.UserID.String()
	if user != nil && user.Name != "" {
		name = user.Name
	}

	c.HTML(
		http.StatusOK,
		"components/modals/delete.html",
		scene.New(c).WithResource(resource.Review, name, "/v2/reviews/"+id.String()),
	)
	return nil
}

// DeleteReview removes a review assignment.
func (s *Server) DeleteReview(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}
	if err = s.store.DeleteReview(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Review)
	}
	if htmx.TriggerDeleteEvent(c, resource.Review) {
		return nil
	}
	c.Status(http.StatusNoContent)
	return nil
}

// reviewViews returns reviewer assignments with each reviewer's completed and
// total human-scoring progress.
// TODO: we may want to refactor this into a big SQL JOIN if it's faster that way.
func (s *Server) reviewViews(ctx context.Context, experimentID ulid.ULID) (out []*api.Review, err error) {
	var (
		experiment  *models.Experiment
		genCur      tidal.Cursor[*models.Generation]
		generations []*models.Generation
		revCur      tidal.Cursor[*models.Review]
		reviews     []*models.Review
		metCur      tidal.Cursor[*models.Metric]
		metrics     []*models.Metric
	)

	err = s.store.WithTx(ctx, &sql.TxOptions{ReadOnly: true}, func(tx *store.Txn) error {
		if experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
			return err
		}

		if revCur, err = tx.ListReviews(filter.Where("experiment_id", filter.Eq, experimentID)); err != nil {
			return err
		}

		if reviews, err = revCur.List(); err != nil {
			revCur.CloseRows()
			return err
		}
		revCur.CloseRows()

		if genCur, err = tx.ListGenerations(filter.Where("experiment_id", filter.Eq, experimentID)); err != nil {
			return err
		}

		if generations, err = genCur.List(); err != nil {
			genCur.CloseRows()
			return err
		}
		genCur.CloseRows()

		if metCur, err = tx.ListMetricsForTask(experiment.TaskID, filter.New()); err != nil {
			return err
		}

		if metrics, err = metCur.List(); err != nil {
			metCur.CloseRows()
			return err
		}
		metCur.CloseRows()

		humanMetrics := make(map[ulid.ULID]struct{})
		for _, metric := range metrics {
			if !metric.System {
				humanMetrics[metric.ID] = struct{}{}
			}
		}

		generationIDs := make(map[ulid.ULID]struct{}, len(generations))
		for _, generation := range generations {
			generationIDs[generation.ID] = struct{}{}
		}

		out = make([]*api.Review, 0, len(reviews))
		for _, review := range reviews {
			var (
				user   *models.User
				scoCur tidal.Cursor[*models.Score]
				scores []*models.Score
			)

			if user, err = tx.RetrieveUser(sql.Named("id", review.UserID)); err != nil {
				return err
			}
			if scoCur, err = tx.ListScores(filter.Where("reviewer_id", filter.Eq, review.UserID)); err != nil {
				return err
			}
			if scores, err = scoCur.List(); err != nil {
				scoCur.CloseRows()
				return err
			}
			scoCur.CloseRows()

			// Group the user scores by generation.
			generationScores := make(map[ulid.ULID]map[ulid.ULID]struct{})
			for _, score := range scores {
				if score.ReviewID.Valid && score.ReviewID.ULID == review.ID {
					if _, ok := generationIDs[score.GenerationID]; !ok {
						continue
					}
					if _, ok := generationScores[score.GenerationID]; !ok {
						generationScores[score.GenerationID] = make(map[ulid.ULID]struct{})
					}
					generationScores[score.GenerationID][score.MetricID] = struct{}{}
				}
			}

			// Only count complete reviews.
			var completed int64
			for _, metrics := range generationScores {
				if len(metrics) == len(humanMetrics) {
					completed++
				}
			}

			out = append(out, api.NewReview(review, user, completed, int64(len(generations))))
		}
		return nil
	})
	return out, err
}
