package postgres

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Feedback Transaction methods
//===========================================================================

const (
	listFeedbackSQL = "SELECT id, generation_id, user_id, experiment_id, testcase_id, scores, created, modified FROM feedback WHERE experiment_id=$1"
)

func (t *Tx) ListFeedback(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	span, spanClose := t.Span("listFeedback")
	defer func() { spanClose(err) }()

	// TODO: handle pagination
	out = &models.FeedbackPage{
		Feedback: make([]*models.Feedback, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listFeedbackSQL, experimentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		feedback := &models.Feedback{}
		if err = feedback.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Feedback = append(out.Feedback, feedback)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("feedback.count", len(out.Feedback)))
	return out, nil
}

const (
	createFeedbackSQL = "INSERT INTO feedback (id, generation_id, user_id, experiment_id, testcase_id, review_id, run_id, scores, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)"
)

func (t *Tx) CreateFeedback(in *models.Feedback) (err error) {
	_, spanClose := t.Span("createFeedback")
	defer func() { spanClose(err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createFeedbackSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveFeedbackSQL = "SELECT * FROM feedback WHERE id=$1"
)

func (t *Tx) RetrieveFeedback(feedbackID ulid.ULID) (out *models.Feedback, err error) {
	_, spanClose := t.Span("retrieveFeedback")
	defer func() { spanClose(err) }()

	out = &models.Feedback{}
	if err = out.Scan(t.QueryRow(retrieveFeedbackSQL, feedbackID)); err != nil {
		return nil, dbe(err)
	}
	return out, nil
}

const (
	generationFeedbackSQL = "SELECT * FROM feedback WHERE generation_id=$1 AND user_id=$2"
)

func (t *Tx) GenerationFeedback(generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	_, spanClose := t.Span("generationFeedback")
	defer func() { spanClose(err) }()

	out = &models.Feedback{}
	if err = out.Scan(t.QueryRow(generationFeedbackSQL, generationID, userID)); err != nil {
		return nil, dbe(err)
	}
	return out, nil
}

const (
	updateFeedbackSQL = "UPDATE feedback SET scores=$1, modified=$2 WHERE id=$3"
)

func (t *Tx) UpdateFeedback(in *models.Feedback) (err error) {
	_, spanClose := t.Span("updateFeedback")
	defer func() { spanClose(err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateFeedbackSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteFeedbackSQL = "DELETE FROM feedback WHERE id=$1"
)

func (t *Tx) DeleteFeedback(feedbackID ulid.ULID) (err error) {
	_, spanClose := t.Span("deleteFeedback")
	defer func() { spanClose(err) }()

	if feedbackID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteFeedbackSQL, feedbackID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Feedback Store methods
//===========================================================================

func (s *Store) ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListFeedback(experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateFeedback(ctx context.Context, in *models.Feedback) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateFeedback(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveFeedback(ctx context.Context, feedbackID ulid.ULID) (out *models.Feedback, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveFeedback(feedbackID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GenerationFeedback(generationID, userID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateFeedback(ctx context.Context, in *models.Feedback) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateFeedback(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteFeedback(ctx context.Context, feedbackID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteFeedback(feedbackID); err != nil {
		return err
	}

	return tx.Commit()
}
