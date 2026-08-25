package store

// Implements store and transaction operations for the Score model.

import (
	"context"
	"database/sql"
	"errors"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	listScoreSummariesSQL = `
	WITH summary AS (
		SELECT generation_id, metric_id, COUNT(*) AS total, AVG(score) AS raw_average FROM scores WHERE metric_id = :metric_id GROUP BY generation_id, metric_id
	),
	score_counts AS (
		SELECT generation_id, metric_id, jsonb_object_agg(score::text, count ORDER by score) AS score_counts
		FROM (
			SELECT generation_id, metric_id, score, COUNT(*) AS count FROM score_rows GROUP BY generation_id, metric_id, score
		) counts
		GROUP BY generation_id, metric_id
	)
	SELECT summary.generation_id, summary.metric_id, summary.total, summary.raw_average, score_counts.score_counts
	FROM summary
	JOIN score_counts USING (generation_id, metric_id)
	ORDER BY summary.generation_id, summary.metric_id
	`
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListScores(filter filter.ListFilter) (tidal.Cursor[*models.Score], error) {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.ListScores(filter)
	}
	return crud.Scores.List(tx.Tx, filter)
}

func (tx *Txn) ListScoreSummaries(metricID ulid.ULID) (summaries []*models.ScoreSummary, err error) {
	var rows *sql.Rows
	if rows, err = tx.Query(listScoreSummariesSQL, sql.Named("metric_id", metricID)); err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var summary models.ScoreSummary
		if err = rows.Scan(&summary.GenerationID, &summary.MetricID, &summary.Total, &summary.RawAverage, &summary.Counts); err != nil {
			return nil, err
		}
		summaries = append(summaries, &summary)
	}
	return summaries, rows.Err()
}

// List scores with user feedback and comments.
func (tx *Txn) ListUserFeedback(query filter.ListFilter) (scores []*models.Score, err error) {
	var cursor tidal.Cursor[*models.Score]
	if cursor, err = tx.ListScores(query); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	if scores, err = cursor.List(); err != nil {
		return nil, err
	}

	// Add user associations
	// TODO: Use table joins instead of multiple queries.
	for _, score := range scores {
		if score.Reviewer, err = tx.RetrieveUser(sql.Named("id", score.ReviewerID)); err != nil {
			return nil, err
		}

		var cursor tidal.Cursor[*models.Comment]
		if cursor, err = tx.ListComments(filter.Where("object_id", filter.Eq, score.GenerationID).And("user_id", filter.Eq, score.ReviewerID)); err != nil {
			return nil, err
		}
		defer cursor.CloseRows()

		if score.Comments, err = cursor.List(); err != nil {
			return nil, err
		}
	}

	return scores, nil
}

func (tx *Txn) CreateScore(row *models.Score) (sql.Result, error) {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.CreateScore(row)
	}
	return crud.Scores.Create(tx.Tx, row)
}

// UpsertScore creates a score or updates the existing row identified by the
// reviewer, generation, and metric composite key.
func (tx *Txn) UpsertScore(row *models.Score) error {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.UpsertScore(row)
	}

	current, err := tx.RetrieveScore(row.ReviewerID, row.GenerationID, row.MetricID)
	if err != nil {
		if errors.Is(err, tidal.ErrNotFound) {
			_, err = tx.CreateScore(row)
			return err
		}
		return err
	}

	current.ReviewID = row.ReviewID
	current.Score = row.Score
	return tx.UpdateScore(current)
}

func (tx *Txn) RetrieveScore(reviewerID, generationID, metricID ulid.ULID) (*models.Score, error) {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.RetrieveScore(reviewerID, generationID, metricID)
	}
	return crud.Scores.Retrieve(tx.Tx,
		sql.Named("reviewer_id", reviewerID),
		sql.Named("generation_id", generationID),
		sql.Named("metric_id", metricID),
	)
}

func (tx *Txn) UpdateScore(row *models.Score) error {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.UpdateScore(row)
	}
	return crud.Scores.Update(tx.Tx, row)
}

func (tx *Txn) DeleteScore(reviewerID, generationID, metricID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ScoreStore); ok {
		return b.DeleteScore(reviewerID, generationID, metricID)
	}
	return crud.Scores.Delete(tx.Tx,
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

// UpsertScore creates or updates one score in a transaction.
func (s *Store) UpsertScore(ctx context.Context, row *models.Score) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpsertScore(row)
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
