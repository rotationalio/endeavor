package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Review Transaction methods
//===========================================================================

const (
	listReviewsSQL = "SELECT id, experiment_id, user_id, status, next_case, created, modified FROM reviews"
)

func (t *Tx) ListReviews(page *models.ReviewCursor) (out *models.ReviewPage, err error) {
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

	return out, nil
}

const (
	createReviewSQL = "INSERT INTO reviews (id, experiment_id, user_id, status, next_case, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7)"
)

func (t *Tx) CreateReview(in *models.Review) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createReviewSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveReviewByIDSQL = "SELECT id, experiment_id, user_id, status, next_case, created, modified FROM reviews WHERE id=$1"
)

func (t *Tx) RetrieveReview(reviewID ulid.ULID) (out *models.Review, err error) {
	if reviewID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Review{}
	if err = out.Scan(t.QueryRow(retrieveReviewByIDSQL, reviewID)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	lookupReviewSQL = "SELECT id, experiment_id, user_id, status, next_case, created, modified FROM reviews WHERE experiment_id=$1 AND user_id=$2"
)

func (t *Tx) LookupReview(experimentID ulid.ULID, userID ulid.ULID) (out *models.Review, err error) {
	if experimentID.IsZero() || userID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Review{}
	if err = out.Scan(t.QueryRow(lookupReviewSQL, experimentID, userID)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateReviewSQL = "UPDATE reviews SET user_id=$1, status=$2, next_case=$3, modified=$4 WHERE id=$5"
)

func (t *Tx) UpdateReview(in *models.Review) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(updateReviewSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	deleteReviewSQL = "DELETE FROM reviews WHERE id=$1"
)

func (t *Tx) DeleteReview(reviewID ulid.ULID) (err error) {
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
