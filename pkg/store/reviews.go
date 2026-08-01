package store

// Implements store and transaction operations for the Review model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListReviews(filter filter.ListFilter) (tidal.Cursor[*models.Review], error) {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.ListReviews(filter)
	}
	return crud.Reviews.List(tx.Tx, filter)
}

func (tx *Txn) CreateReview(review *models.Review) (sql.Result, error) {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.CreateReview(review)
	}
	return crud.Reviews.Create(tx.Tx, review)
}

func (tx *Txn) RetrieveReview(id ulid.ULID) (*models.Review, error) {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.RetrieveReview(id)
	}
	return crud.Reviews.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateReview(review *models.Review) error {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.UpdateReview(review)
	}
	return crud.Reviews.Update(tx.Tx, review)
}

func (tx *Txn) DeleteReview(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ReviewStore); ok {
		return b.DeleteReview(id)
	}
	return crud.Reviews.Delete(tx.Tx, sql.Named("id", id))
}

// ReviewProgress contains the score-derived completion state for a review.
type ReviewProgress struct {
	Completed int64
	Total     int64
}

// CalculateReviewProgress counts actual experiment generations and human
// metrics, then matches scores to the review's reviewer and review ID.
func (tx *Txn) CalculateReviewProgress(review *models.Review) (progress ReviewProgress, err error) {
	var (
		generationCursor tidal.Cursor[*models.Generation]
		metricCursor     tidal.Cursor[*models.Metric]
		scoreCursor      tidal.Cursor[*models.Score]
		generations      []*models.Generation
		metrics          []*models.Metric
		scores           []*models.Score
		experiment       *models.Experiment
	)

	if experiment, err = tx.RetrieveExperiment(sql.Named("id", review.ExperimentID)); err != nil {
		return progress, err
	}
	if generationCursor, err = tx.ListGenerations(filter.Where("experiment_id", filter.Eq, review.ExperimentID)); err != nil {
		return progress, err
	}
	if generations, err = generationCursor.List(); err != nil {
		generationCursor.CloseRows()
		return progress, err
	}
	generationCursor.CloseRows()

	if metricCursor, err = tx.ListMetricsForTask(experiment.TaskID, filter.New()); err != nil {
		return progress, err
	}
	if metrics, err = metricCursor.List(); err != nil {
		metricCursor.CloseRows()
		return progress, err
	}
	metricCursor.CloseRows()

	generationIDs := make(map[ulid.ULID]struct{}, len(generations))
	for _, generation := range generations {
		generationIDs[generation.ID] = struct{}{}
	}
	humanMetricIDs := make(map[ulid.ULID]struct{}, len(metrics))
	for _, metric := range metrics {
		if !metric.System {
			humanMetricIDs[metric.ID] = struct{}{}
		}
	}
	progress.Total = int64(len(generationIDs) * len(humanMetricIDs))

	if scoreCursor, err = tx.ListScores(filter.Where("reviewer_id", filter.Eq, review.UserID)); err != nil {
		return progress, err
	}
	if scores, err = scoreCursor.List(); err != nil {
		scoreCursor.CloseRows()
		return progress, err
	}
	scoreCursor.CloseRows()

	for _, score := range scores {
		if score.ReviewID.Valid && score.ReviewID.ULID == review.ID {
			if _, ok := generationIDs[score.GenerationID]; ok {
				if _, ok = humanMetricIDs[score.MetricID]; ok {
					progress.Completed++
				}
			}
		}
	}
	return progress, nil
}

// UpdateReviewProgress recalculates and persists the score-derived review
// status. Archived reviews are intentionally left unchanged.
func (tx *Txn) UpdateReviewProgress(review *models.Review) (ReviewProgress, error) {
	progress, err := tx.CalculateReviewProgress(review)
	if err != nil {
		return progress, err
	}

	if review.Status == enum.ReviewStatusArchived {
		return progress, nil
	}

	next := enum.ReviewStatusInvited
	switch {
	case progress.Total == 0 || progress.Completed >= progress.Total:
		next = enum.ReviewStatusCompleted
	case progress.Completed > 0:
		next = enum.ReviewStatusInProgress
	}

	if review.Status != next {
		review.Status = next
		if err := tx.UpdateReview(review); err != nil {
			return progress, err
		}
	}
	return progress, nil
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListReviews(ctx context.Context, filter filter.ListFilter) (out []*models.Review, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Review]
		if cursor, terr = tx.ListReviews(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateReview(ctx context.Context, review *models.Review) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateReview(review)
		return err
	})
}

func (s *Store) RetrieveReview(ctx context.Context, id ulid.ULID) (review *models.Review, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		review, terr = tx.RetrieveReview(id)
		return terr
	})
	return review, err
}

// CalculateReviewProgress returns score-derived completion counts without
// changing the review status.
func (s *Store) CalculateReviewProgress(ctx context.Context, reviewID ulid.ULID) (progress ReviewProgress, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		review, terr := tx.RetrieveReview(reviewID)
		if terr != nil {
			return terr
		}
		progress, terr = tx.CalculateReviewProgress(review)
		return terr
	})
	return progress, err
}

// UpdateReviewProgress recalculates completion and persists the appropriate
// review status in one transaction.
func (s *Store) UpdateReviewProgress(ctx context.Context, reviewID ulid.ULID) (progress ReviewProgress, err error) {
	err = s.WithTx(ctx, nil, func(tx *Txn) (terr error) {
		review, terr := tx.RetrieveReview(reviewID)
		if terr != nil {
			return terr
		}
		progress, terr = tx.UpdateReviewProgress(review)
		return terr
	})
	return progress, err
}

func (s *Store) UpdateReview(ctx context.Context, review *models.Review) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateReview(review)
	})
}

func (s *Store) DeleteReview(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteReview(id)
		return err
	})
}
