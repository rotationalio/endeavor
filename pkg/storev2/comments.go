package store

// Implements store and transaction operations for the Comment model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var comments *tidal.CRUD[*models.Comment] = tidal.New[*models.Comment]("comments")

//===========================================================================
// SQL Statements
//===========================================================================

// TODO: implement DeleteAllComments for experiment/generation delete cascades (v1 parity).
// TODO: implement RetrieveCommentWithUserAndReplies for v1 user join and reply hydration.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListComments(filter filter.ListFilter) (tidal.Cursor[*models.Comment], error) {
	if b, ok := tx.Tx.(CommentStore); ok {
		return b.ListComments(filter)
	}
	return comments.List(tx.Tx, filter)
}

func (tx *Txn) CreateComment(comment *models.Comment) (sql.Result, error) {
	if b, ok := tx.Tx.(CommentStore); ok {
		return b.CreateComment(comment)
	}
	return comments.Create(tx.Tx, comment)
}

func (tx *Txn) RetrieveComment(id ulid.ULID) (*models.Comment, error) {
	if b, ok := tx.Tx.(CommentStore); ok {
		return b.RetrieveComment(id)
	}
	return comments.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateComment(comment *models.Comment) error {
	if b, ok := tx.Tx.(CommentStore); ok {
		return b.UpdateComment(comment)
	}
	return comments.Update(tx.Tx, comment)
}

func (tx *Txn) DeleteComment(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(CommentStore); ok {
		return b.DeleteComment(id)
	}
	return comments.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListComments(ctx context.Context, filter filter.ListFilter) (out []*models.Comment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Comment]
		if cursor, terr = tx.ListComments(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateComment(ctx context.Context, comment *models.Comment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateComment(comment)
		return err
	})
}

func (s *Store) RetrieveComment(ctx context.Context, id ulid.ULID) (comment *models.Comment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		comment, terr = tx.RetrieveComment(id)
		return terr
	})
	return comment, err
}

func (s *Store) UpdateComment(ctx context.Context, comment *models.Comment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateComment(comment)
	})
}

func (s *Store) DeleteComment(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteComment(id)
		return err
	})
}
