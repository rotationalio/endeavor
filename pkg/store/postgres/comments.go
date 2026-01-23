package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// ===========================================================================
// Generation Comments Transaction Methods
// ===========================================================================
const (
	listCommentsSQL = "SELECT id, user_id, content, created, modified FROM generation_comments WHERE generation_id=$1"
)

func (t *Tx) ListComments(objectID ulid.ULID, page *models.ULIDCursor) (out *models.CommentPage, err error) {
	out = &models.CommentPage{
		Comments: make([]*models.Comment, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listCommentsSQL, objectID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		comment := &models.Comment{}
		if err = comment.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Comments = append(out.Comments, comment)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createCommentSQL = "INSERT INTO generation_comments (id, generation_id, user_id, content, created, modified) VALUES ($2, $1, $3, $4, $5, $6)"
)

func (t *Tx) CreateComment(comment *models.Comment) (err error) {
	if !comment.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = comment.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createCommentSQL, comment.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveCommentSQL = "SELECT id, user_id, content, created, modified FROM generation_comments WHERE id=$1"
)

func (t *Tx) RetrieveComment(commentID ulid.ULID) (out *models.Comment, err error) {
	if commentID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Comment{}
	if err = out.Scan(t.QueryRow(retrieveCommentSQL, commentID)); err != nil {
		return nil, dbe(err)
	}
	return out, nil
}

const (
	updateCommentSQL = "UPDATE generation_comments SET user_id=$1, content=$2, modified=$3 WHERE id=$4 AND generation_id=$5"
)

func (t *Tx) UpdateComment(comment *models.Comment) (err error) {
	if comment.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = comment.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateCommentSQL, comment.Params()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteCommentSQL = "DELETE FROM generation_comments WHERE id=$1 AND generation_id=$2"
)

func (t *Tx) DeleteComment(commentID ulid.ULID) (err error) {
	if commentID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteCommentSQL, commentID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Generation Comments Store Methods
//===========================================================================

func (s *Store) ListComments(ctx context.Context, objectID ulid.ULID, page *models.ULIDCursor) (out *models.CommentPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListComments(objectID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateComment(ctx context.Context, comment *models.Comment) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateComment(comment); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveComment(ctx context.Context, commentID ulid.ULID) (out *models.Comment, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveComment(commentID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateComment(ctx context.Context, comment *models.Comment) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateComment(comment); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteComment(ctx context.Context, commentID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteComment(commentID); err != nil {
		return err
	}

	return tx.Commit()
}
