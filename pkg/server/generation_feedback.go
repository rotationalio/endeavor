package server

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// ListGenerationMetrics returns task metrics with the current reviewer's
// existing human score and computed metric values.
func (s *Server) ListGenerationMetrics(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         ulid.ULID
		generation *models.Generation
		taskID     ulid.ULID
		metrics    []*models.Metric
		scores     []*models.Score
		userID     ulid.ULID
		out        *api.MetricsList
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if userID, herr = userFromClaims(c); herr != nil {
		return herr
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		if generation, err = tx.RetrieveGeneration(id); err != nil {
			return err
		}
		if taskID, err = generationTaskID(tx, generation); err != nil {
			return err
		}

		metricCursor, cursorErr := tx.ListMetricsForTask(taskID, filter.New())
		if cursorErr != nil {
			return cursorErr
		}
		metrics, err = metricCursor.List()
		metricCursor.CloseRows()
		if err != nil {
			return err
		}

		scoreCursor, cursorErr := tx.ListScores(filter.Where("reviewer_id", filter.Eq, userID).
			And("generation_id", filter.Eq, generation.ID))
		if cursorErr != nil {
			return cursorErr
		}
		scores, err = scoreCursor.List()
		scoreCursor.CloseRows()
		return err
	}); err != nil {
		if errors.Is(err, errors.ErrGenerationParent) {
			return api.Error(http.StatusUnprocessableEntity, err, err.Error())
		}
		return s.ReplyStoreError(err, resource.Generation)
	}

	scoreValues := make(map[ulid.ULID]float64, len(scores))
	for _, score := range scores {
		scoreValues[score.MetricID] = score.Score
	}

	query := &api.MetricListQuery{}
	out = api.NewMetricsList(metrics, &query.PageQuery)
	for _, metric := range out.Metrics {
		if value, ok := scoreValues[metric.ID]; ok {
			value := value
			metric.Value = &value
		}
	}
	for _, metric := range metrics {
		if !metric.System || !metric.SystemID.Valid {
			continue
		}
		value, scoreErr := evaluation.Score(metric.SystemID.Int16, generation)
		if scoreErr != nil {
			return api.Error(http.StatusInternalServerError, scoreErr, "could not calculate generation metric")
		}
		for _, output := range out.Metrics {
			if output.ID == metric.ID {
				output.Value = &value
				break
			}
		}
	}

	data := scene.New(c).WithAPIData(out)
	data["GenerationID"] = generation.ID
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/generations/partials/metrics.html",
		HTMLData: data,
	})
	return nil
}

// SubmitGenerationFeedback validates and transactionally upserts generation
// scores, creating a reviewer assignment for the authenticated user when needed.
func (s *Server) SubmitGenerationFeedback(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		generationID ulid.ULID
		generation   *models.Generation
		experiment   *models.Experiment
		claims       *auth.Claims
		review       *models.Review
		metrics      []*models.Metric
		in           *api.GenerationFeedback
		scores       map[ulid.ULID]float64
		userID       ulid.ULID
		progress     store.ReviewProgress
	)

	if generationID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if userID, herr = userFromClaims(c); herr != nil {
		return herr
	}
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	in = &api.GenerationFeedback{}
	if err = c.ShouldBindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation feedback")
	}
	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate generation feedback")
	}
	if scores, err = in.ModelScores(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate generation feedback")
	}
	if len(scores) == 0 {
		return api.Error(http.StatusUnprocessableEntity, errors.ValidationError(nil, errors.MissingField("scores")), "feedback cannot be empty")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if generation, err = tx.RetrieveGeneration(generationID); err != nil {
			return err
		}
		if !generation.ExperimentID.Valid || generation.ExperimentID.ULID.IsZero() {
			return errors.ErrGenerationParent
		}
		if experiment, err = tx.RetrieveExperiment(sql.Named("id", generation.ExperimentID.ULID)); err != nil {
			return err
		}
		if !in.GenerationID.IsZero() && in.GenerationID != generation.ID {
			return errors.ValidationError(nil, errors.IncorrectField("generation_id", "does not match the path"))
		}

		// The user cache is normally populated by Quarterdeck's sync webhook,
		// but feedback can arrive before that webhook. Ensure the reviewer
		// foreign key is valid using the authenticated user's claims.
		if _, err = tx.RetrieveUser(sql.Named("id", userID)); err != nil {
			if !errors.Is(err, errors.ErrNotFound) && !errors.Is(err, errors.TidalErrNotFound) {
				return err
			}
			now := fields.TimeNow()
			if _, err = tx.CreateUserAsIs(&models.User{
				BaseModel: tidal.BaseModel{ID: userID, Created: now, Modified: now},
				Name:      claims.Name,
				Email:     claims.Email,
				Avatar:    sql.NullString{String: claims.Gravatar, Valid: claims.Gravatar != ""},
				Cached:    now,
			}); err != nil {
				return err
			}
		}

		reviewCursor, cursorErr := tx.ListReviews(filter.Where("experiment_id", filter.Eq, experiment.ID).
			And("user_id", filter.Eq, userID))
		if cursorErr != nil {
			return cursorErr
		}
		var reviews []*models.Review
		reviews, err = reviewCursor.List()
		reviewCursor.CloseRows()
		if err != nil {
			return err
		}
		if len(reviews) == 0 {
			review = &models.Review{
				ExperimentID: experiment.ID,
				UserID:       userID,
				Status:       enum.ReviewStatusInvited,
			}
			if _, err = tx.CreateReview(review); err != nil {
				return err
			}
		} else {
			review = reviews[0]
		}
		if review.Status == enum.ReviewStatusArchived {
			return errors.New("review assignment is archived")
		}

		metricCursor, cursorErr := tx.ListMetricsForTask(experiment.TaskID, filter.New())
		if cursorErr != nil {
			return cursorErr
		}
		metrics, err = metricCursor.List()
		metricCursor.CloseRows()
		if err != nil {
			return err
		}

		metricByID := make(map[ulid.ULID]*models.Metric, len(metrics))
		for _, metric := range metrics {
			metricByID[metric.ID] = metric
		}
		for metricID, value := range scores {
			metric, ok := metricByID[metricID]
			if !ok {
				return errors.ValidationError(nil, errors.IncorrectField("scores", "contains a metric that does not belong to the generation task"))
			}
			if metric.System {
				return errors.ValidationError(nil, errors.IncorrectField("scores", "computed metrics cannot receive human scores"))
			}
			if validationErr := api.ScoreValidator(value).Validate(metric); validationErr != nil {
				return validationErr
			}
		}

		reviewID := ulid.NullULID{ULID: review.ID, Valid: true}
		for metricID, value := range scores {
			if err = tx.UpsertScore(&models.Score{
				ReviewerID:   userID,
				GenerationID: generation.ID,
				MetricID:     metricID,
				ReviewID:     reviewID,
				Score:        value,
			}); err != nil {
				return err
			}
		}
		progress, err = tx.UpdateReviewProgress(review)
		return err
	}); err != nil {
		if errors.Is(err, errors.ErrGenerationParent) {
			return api.Error(http.StatusUnprocessableEntity, err, "generation is not associated with an experiment")
		}
		if errors.Is(err, errors.ErrNotFound) || errors.Is(err, errors.TidalErrNotFound) {
			return s.ReplyStoreError(err, resource.Generation)
		}
		if _, ok := err.(errors.ValidationErrors); ok {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate generation feedback")
		}
		// ValidationError is intentionally wrapped by the API error helpers, so
		// identify the domain validation detail by checking the error detail type
		// through the standard response path below.
		if errors.Is(err, errors.ErrConstraint) {
			return api.Error(http.StatusUnprocessableEntity, err, "could not save generation feedback")
		}
		return s.ReplyStoreError(err, resource.Generation)
	}

	response := &api.GenerationFeedbackResponse{
		Success:      true,
		GenerationID: generation.ID,
		ReviewID:     review.ID,
		Status:       review.Status.String(),
		Completed:    progress.Completed,
		Total:        progress.Total,
		Scores:       make(map[string]float64, len(scores)),
	}
	for metricID, value := range scores {
		response.Scores[metricID.String()] = value
	}

	if htmx.Trigger(c, "feedback-updated") {
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

// generationTaskID returns the task that owns the generation's experiment or
// release parent. Generations must have exactly one of those parents.
func generationTaskID(tx *store.Txn, generation *models.Generation) (ulid.ULID, error) {
	hasRelease := generation.ReleaseID.Valid && !generation.ReleaseID.ULID.IsZero()
	hasExperiment := generation.ExperimentID.Valid && !generation.ExperimentID.ULID.IsZero()
	if hasRelease == hasExperiment {
		return ulid.ULID{}, errors.ErrGenerationParent
	}
	if hasExperiment {
		experiment, err := tx.RetrieveExperiment(sql.Named("id", generation.ExperimentID.ULID))
		if err != nil {
			return ulid.ULID{}, err
		}
		return experiment.TaskID, nil
	}
	release, err := tx.RetrieveRelease(generation.ReleaseID.ULID)
	if err != nil {
		return ulid.ULID{}, err
	}
	return release.TaskID, nil
}
