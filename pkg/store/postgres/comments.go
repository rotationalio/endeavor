package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// ===========================================================================
// Generation Comments Transaction Methods
// ===========================================================================
const (
	listCommentsSQL = "SELECT c.id, c.object_id, c.object_type, c.user_id, c.content, c.reply_to, c.created, c.modified, u.id, u.name, u.email, u.avatar FROM comments c LEFT JOIN users u ON c.user_id = u.id WHERE c.object_id=$1 AND c.object_type=$2"
)

func (t *Tx) ListComments(objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (out *models.CommentPage, err error) {
	span, spanClose := t.Span("listComments")
	defer func() { spanClose(err) }()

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

	span.SetAttributes(attribute.Int("comments.count", len(out.Comments)))
	return out, nil
}

const (
	createCommentSQL = "INSERT INTO comments (id, object_id, object_type, user_id, content, reply_to, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)"
)

func (t *Tx) CreateComment(comment *models.Comment) (err error) {
	_, spanClose := t.Span("createComment")
	defer func() { spanClose(err) }()

	if !comment.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = comment.Prepare(); err != nil {
		return err
	}

	if err = t.commentConstraints(comment.UserID, comment.ObjectID, comment.ObjectType); err != nil {
		return err
	}

	if _, err = t.Exec(createCommentSQL, comment.Params()...); err != nil {
		return dbe(err)
	}

	// Update the comment with the user information and other associated data from the database.
	if err = comment.Scan(t.QueryRow(retrieveCommentSQL, comment.ID)); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveCommentSQL = "SELECT c.id, c.object_id, c.object_type, c.user_id, c.content, c.reply_to, c.created, c.modified, u.id, u.name, u.email, u.avatar FROM comments c LEFT JOIN users u ON c.user_id = u.id WHERE c.id=$1 ORDER BY created ASC"
	retrieveRepliesSQL = "SELECT c.id, c.object_id, c.object_type, c.user_id, c.content, c.reply_to, c.created, c.modified, u.id, u.name, u.email, u.avatar FROM comments c LEFT JOIN users u ON c.user_id = u.id WHERE c.reply_to=$1 ORDER BY created ASC"
)

func (t *Tx) RetrieveComment(commentID ulid.ULID) (out *models.Comment, err error) {
	_, spanClose := t.Span("retrieveComment")
	defer func() { spanClose(err) }()

	if commentID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Comment{}
	if err = out.Scan(t.QueryRow(retrieveCommentSQL, commentID)); err != nil {
		return nil, dbe(err)
	}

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
	_, spanClose := t.Span("updateComment")
	defer func() { spanClose(err) }()

	if comment.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = comment.Prepare(); err != nil {
		return err
	}

	if err = t.commentConstraints(comment.UserID, comment.ObjectID, comment.ObjectType); err != nil {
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
	_, spanClose := t.Span("deleteComment")
	defer func() { spanClose(err) }()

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
	_, spanClose := t.Span("deleteAllComments")
	defer func() { spanClose(err) }()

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

const (
	userExistsSQL   = "SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)"
	objectExistsSQL = "SELECT EXISTS(SELECT 1 FROM %s WHERE id=$1)"
)

func (t *Tx) commentConstraints(userID, objectID ulid.ULID, objectType enum.ContentType) (err error) {
	_, spanClose := t.Span("commentConstraints")
	defer func() { spanClose(err) }()

	if exists, err := t.userExists(userID); err != nil {
		return err
	} else if !exists {
		return errors.ErrDBReference
	}

	if exists, err := t.objectExists(objectID, objectType); err != nil {
		return err
	} else if !exists {
		return errors.ErrDBReference
	}

	return nil
}

func (t *Tx) userExists(userID ulid.ULID) (exists bool, err error) {
	_, spanClose := t.Span("userExists")
	defer func() { spanClose(err) }()

	if err = t.QueryRow(userExistsSQL, userID).Scan(&exists); err != nil {
		return false, dbe(err)
	}
	return exists, nil
}

func (t *Tx) objectExists(objectID ulid.ULID, objectType enum.ContentType) (exists bool, err error) {
	_, spanClose := t.Span("objectExists")
	defer func() { spanClose(err) }()

	if err = t.QueryRow(fmt.Sprintf(objectExistsSQL, objectType.Pluralize()), objectID).Scan(&exists); err != nil {
		return false, dbe(err)
	}
	return exists, nil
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
