package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// ===========================================================================
// Generation Comments Transaction Methods
// ===========================================================================
const (
	listCommentsSQL = "SELECT id, object_id, object_type, user_id, content, reply_to, created, modified FROM comments WHERE object_id=$1 AND object_type=$2"
)

func (t *Tx) ListComments(objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (out *models.CommentPage, err error) {
	out = &models.CommentPage{
		Comments: make([]*models.Comment, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listCommentsSQL, objectID, objectType); err != nil {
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
	createCommentSQL = "INSERT INTO comments (id, object_id, object_type, user_id, content, reply_to, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)"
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
	retrieveCommentSQL = "SELECT id, object_id, object_type, user_id, content, reply_to, created, modified FROM comments WHERE id=$1 ORDER BY created ASC"
	retrieveRepliesSQL = "SELECT id, object_id, object_type, user_id, content, reply_to, created, modified FROM comments WHERE reply_to=$1 ORDER BY created ASC"
)

func (t *Tx) RetrieveComment(commentID ulid.ULID) (out *models.Comment, err error) {
	if commentID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Comment{}
	if err = out.Scan(t.QueryRow(retrieveCommentSQL, commentID)); err != nil {
		return nil, dbe(err)
	}

	// Load the user who made the comment
	var user *models.User
	if user, err = t.RetrieveUser(out.UserID); err != nil {
		return nil, err
	}
	out.SetUser(user)

	// Load the replies to the comment
	var rows *sql.Rows
	if rows, err = t.Query(retrieveRepliesSQL, commentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	var replies []*models.Comment
	for rows.Next() {
		reply := &models.Comment{}
		if err = reply.Scan(rows); err != nil {
			return nil, dbe(err)
		}

		// Load the user who made the reply
		if user, err = t.RetrieveUser(reply.UserID); err != nil {
			return nil, err
		}
		reply.SetUser(user)
		replies = append(replies, reply)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	out.SetReplies(replies)
	return out, nil
}

const (
	updateCommentSQL = "UPDATE comments SET content=$1, modified=$2 WHERE id=$3"
)

func (t *Tx) UpdateComment(comment *models.Comment) (err error) {
	if comment.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = comment.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateCommentSQL, comment.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteCommentSQL = "DELETE FROM comments WHERE id=$1"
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

const (
	deleteAllCommentsSQL = "DELETE FROM comments WHERE object_id=$1 AND object_type=$2"
)

func (t *Tx) DeleteAllComments(objectID ulid.ULID, objectType enum.ContentType) (err error) {
	if objectID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = t.Exec(deleteAllCommentsSQL, objectID, objectType); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return dbe(err)
	}

	// Do not return an error if no comments were deleted, this is expected if the
	// object does not have any comments associated with it.
	return nil
}

//===========================================================================
// Generation Comments Store Methods
//===========================================================================

func (s *Store) ListComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (out *models.CommentPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListComments(objectID, objectType, page); err != nil {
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

func (s *Store) DeleteAllComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteAllComments(objectID, objectType); err != nil {
		return err
	}
	return tx.Commit()
}
