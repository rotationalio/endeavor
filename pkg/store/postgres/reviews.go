package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Review Transaction methods
//===========================================================================

const (
	listReviewsSQL = "SELECT r.id, r.experiment_id, r.user_id, r.status, r.next_case, r.completed, r.total, r.created, r.modified, u.id, u.name, u.email, u.avatar, u.created, u.modified FROM reviews_v1 r LEFT JOIN users_v1 u ON r.user_id = u.id"
)

func (t *Tx) ListReviews(page *models.ReviewCursor) (out *models.ReviewPage, err error) {
	span, spanEnd := t.Span("listReviews", concatAttrs(reviewCursorAttrs(page), ulidCursorAttrs(&page.ULIDCursor))...)
	defer func() { spanEnd("listed reviews", err) }()

	// TODO: handle pagination
	out = &models.ReviewPage{
		Reviews: make([]*models.Review, 0),
	}

	params := make([]any, 0, 2)
	query := listReviewsSQL
	filter := make([]string, 0, 2)

	if !page.ExperimentID.IsZero() {
		params = append(params, page.ExperimentID)
		filter = append(filter, fmt.Sprintf("experiment_id=$%d", len(params)))
	}

	if !page.UserID.IsZero() {
		params = append(params, page.UserID)
		filter = append(filter, fmt.Sprintf("user_id=$%d", len(params)))
	}

	if len(filter) > 0 {
		query += " WHERE " + strings.Join(filter, " AND ")
	}

	var rows *sql.Rows
	if rows, err = t.Query(query, params...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		review := &models.Review{}
		if err = review.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Reviews = append(out.Reviews, review)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("reviews.count", len(out.Reviews)))
	return out, nil
}

const (
	createReviewSQL = "INSERT INTO reviews_v1 (id, experiment_id, user_id, status, next_case, completed, total, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)"
)

func (t *Tx) CreateReview(in *models.Review) (err error) {
	span, spanEnd := t.Span("createReview", concatAttrs(teltrace.UlidAttrs("experiment.id", in.ExperimentID), teltrace.UlidAttrs("user.id", in.UserID))...)
	defer func() { spanEnd("created review", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("review.id", in.ID), teltrace.UlidAttrs("experiment.id", in.ExperimentID), teltrace.UlidAttrs("user.id", in.UserID))...)

	if _, err = t.Exec(createReviewSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveReviewByIDSQL = "SELECT r.id, r.experiment_id, r.user_id, r.status, r.next_case, r.completed, r.total, r.created, r.modified, u.id, u.name, u.email, u.avatar, u.created, u.modified FROM reviews_v1 r LEFT JOIN users_v1 u ON r.user_id = u.id WHERE r.id=$1"
)

func (t *Tx) RetrieveReview(reviewID ulid.ULID) (out *models.Review, err error) {
	span, spanEnd := t.Span("retrieveReview", teltrace.UlidAttrs("review.id", reviewID)...)
	defer func() { spanEnd("retrieved review", err) }()

	if reviewID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Review{}
	if err = out.Scan(t.QueryRow(retrieveReviewByIDSQL, reviewID)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("review.id", out.ID), teltrace.UlidAttrs("experiment.id", out.ExperimentID), teltrace.UlidAttrs("user.id", out.UserID))...)
	return out, nil
}

const (
	lookupReviewSQL = "SELECT r.id, r.experiment_id, r.user_id, r.status, r.next_case, r.completed, r.total, r.created, r.modified, u.id, u.name, u.email, u.avatar, u.created, u.modified FROM reviews_v1 r LEFT JOIN users_v1 u ON r.user_id = u.id WHERE r.experiment_id=$1 AND r.user_id=$2"
)

func (t *Tx) LookupReview(experimentID ulid.ULID, userID ulid.ULID) (out *models.Review, err error) {
	span, spanEnd := t.Span("lookupReview", concatAttrs(teltrace.UlidAttrs("experiment.id", experimentID), teltrace.UlidAttrs("user.id", userID))...)
	defer func() { spanEnd("looked up review", err) }()

	if experimentID.IsZero() || userID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Review{}
	if err = out.Scan(t.QueryRow(lookupReviewSQL, experimentID, userID)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("review.id", out.ID), teltrace.UlidAttrs("experiment.id", out.ExperimentID), teltrace.UlidAttrs("user.id", out.UserID))...)
	return out, nil
}

const (
	updateReviewSQL = "UPDATE reviews_v1 SET user_id=$1, status=$2, next_case=$3, completed=$5, total=$6, modified=$7 WHERE id=$8"
)

func (t *Tx) UpdateReview(in *models.Review) (err error) {
	span, spanEnd := t.Span("updateReview", concatAttrs(teltrace.UlidAttrs("review.id", in.ID), teltrace.UlidAttrs("experiment.id", in.ExperimentID), teltrace.UlidAttrs("user.id", in.UserID))...)
	defer func() { spanEnd("updated review", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(enumStringAttr("review.status", in.Status))

	if _, err = t.Exec(updateReviewSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	countReviewCompletedSQL = "SELECT COUNT(id) AS completed FROM feedback_v1 WHERE review_id=$1 AND scores IS NOT NULL AND scores != '{}'::jsonb"
	countReviewTotalSQL     = "SELECT COUNT(id) AS total FROM generations_v1 WHERE experiment_id=(SELECT experiment_id FROM reviews_v1 WHERE id=$1)"
	updateReviewCountsSQL   = "UPDATE reviews_v1 SET status=$1, completed=$2, total=$3, modified=NOW() WHERE id=$4"
)

func (t *Tx) UpdateReviewCounts(reviewID ulid.ULID) (err error) {
	span, spanEnd := t.Span("updateReviewCounts", teltrace.UlidAttrs("review.id", reviewID)...)
	defer func() { spanEnd("updated review counts", err) }()

	if reviewID.IsZero() {
		return errors.ErrMissingID
	}

	var (
		completed int64
		total     int64
		status    enum.ReviewStatus
	)

	if err = t.QueryRow(countReviewCompletedSQL, reviewID).Scan(&completed); err != nil {
		return dbe(err)
	}

	if err = t.QueryRow(countReviewTotalSQL, reviewID).Scan(&total); err != nil {
		return dbe(err)
	}

	switch {
	case completed == 0:
		status = enum.ReviewStatusStarted
	case completed == total:
		status = enum.ReviewStatusCompleted
	default:
		status = enum.ReviewStatusInProgress
	}

	if _, err = t.Exec(updateReviewCountsSQL, status, completed, total, reviewID); err != nil {
		return dbe(err)
	}

	span.SetAttributes(
		enumStringAttr("review.status", status),
		attribute.Int64("review.completed", completed),
		attribute.Int64("review.total", total),
	)
	return nil
}

const (
	deleteReviewSQL = "DELETE FROM reviews_v1 WHERE id=$1"
)

func (t *Tx) DeleteReview(reviewID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteReview", teltrace.UlidAttrs("review.id", reviewID)...)
	defer func() { spanEnd("deleted review", err) }()

	if reviewID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteReviewSQL, reviewID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Review Store methods
//===========================================================================

func (s *Store) ListReviews(ctx context.Context, page *models.ReviewCursor) (out *models.ReviewPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListReviews(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateReview(ctx context.Context, in *models.Review) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateReview(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveReview(ctx context.Context, reviewID ulid.ULID) (out *models.Review, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveReview(reviewID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) LookupReview(ctx context.Context, experimentID ulid.ULID, userID ulid.ULID) (out *models.Review, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.LookupReview(experimentID, userID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateReview(ctx context.Context, in *models.Review) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateReview(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) UpdateReviewCounts(ctx context.Context, reviewID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateReviewCounts(reviewID); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteReview(ctx context.Context, reviewID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteReview(reviewID); err != nil {
		return err
	}

	return tx.Commit()
}
