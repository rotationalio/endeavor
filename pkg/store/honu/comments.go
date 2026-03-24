//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Generation Comments Transaction Methods
//===========================================================================

func (t *Tx) CreateComment(comment *models.Comment) error {
	return errors.ErrNotImplemented
}

func (t *Tx) ListComments(objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) RetrieveComment(commentID ulid.ULID) (*models.Comment, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateComment(comment *models.Comment) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteComment(commentID ulid.ULID) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteAllComments(objectID ulid.ULID, objectType enum.ContentType) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Generation Comments Store Methods
//===========================================================================

func (s *Store) ListComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateComment(ctx context.Context, comment *models.Comment) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveComment(ctx context.Context, commentID ulid.ULID) (*models.Comment, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateComment(ctx context.Context, comment *models.Comment) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteComment(ctx context.Context, commentID ulid.ULID) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteAllComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) error {
	return errors.ErrNotImplemented
}
