package store

// Implements store and transaction operations for the Score model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var scores = NewComposite[*models.Score]("scores", "reviewer_id", "generation_id", "metric_id")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.
//
// TODO: score aggregation and batch write helpers may be added here later, e.g.:
//   - UpsertScoresForReview(reviewer, generation, []metric scores) in one txn
//   - ListScoresByGeneration / aggregate averages or counts by metric
//   - CountCompletedScoresForReview(review_id) for review progress UI
// v1 stored JSON scores on feedback/generations; v2 uses this normalized table.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListScores(filter filter.ListFilter) (tidal.Cursor[*models.Score], error) {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.ListScores(filter)
	}
	return scores.List(tx.Tx, filter)
}

func (tx *Txn) CreateScore(row *models.Score) (sql.Result, error) {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.CreateScore(row)
	}
	return scores.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveScore(reviewerID, generationID, metricID ulid.ULID) (*models.Score, error) {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.RetrieveScore(reviewerID, generationID, metricID)
	}
	return scores.Retrieve(tx.Tx,
		sql.Named("reviewer_id", reviewerID),
		sql.Named("generation_id", generationID),
		sql.Named("metric_id", metricID),
	)
}

func (tx *Txn) UpdateScore(row *models.Score) error {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.UpdateScore(row)
	}
	return scores.Update(tx.Tx, row)
}

func (tx *Txn) DeleteScore(reviewerID, generationID, metricID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.DeleteScore(reviewerID, generationID, metricID)
	}
	return scores.Delete(tx.Tx,
		sql.Named("reviewer_id", reviewerID),
		sql.Named("generation_id", generationID),
		sql.Named("metric_id", metricID),
	)
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListScores(ctx context.Context, filter filter.ListFilter) (out []*models.Score, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Score]
		if cursor, terr = tx.ListScores(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateScore(ctx context.Context, row *models.Score) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateScore(row)
		return err
	})
}

func (s *Store) RetrieveScore(ctx context.Context, reviewerID, generationID, metricID ulid.ULID) (row *models.Score, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveScore(reviewerID, generationID, metricID)
		return terr
	})
	return row, err
}

func (s *Store) UpdateScore(ctx context.Context, row *models.Score) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateScore(row)
	})
}

func (s *Store) DeleteScore(ctx context.Context, reviewerID, generationID, metricID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteScore(reviewerID, generationID, metricID)
		return err
	})
}
