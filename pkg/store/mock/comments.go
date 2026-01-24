package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Generation Comments Transaction Methods
//===========================================================================

func (t *Tx) CreateComment(comment *models.Comment) error {
	return nil
}

func (t *Tx) ListComments(objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error) {
	return nil, nil
}

func (t *Tx) RetrieveComment(commentID ulid.ULID) (*models.Comment, error) {
	return nil, nil
}

func (t *Tx) UpdateComment(comment *models.Comment) error {
	return nil
}

func (t *Tx) DeleteComment(commentID ulid.ULID) error {
	return nil
}

func (t *Tx) DeleteAllComments(objectID ulid.ULID, objectType enum.ContentType) error {
	return nil
}

//===========================================================================
// Generation Comments Store Methods
//===========================================================================

func (s *Store) ListComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error) {
	return nil, nil
}

func (s *Store) CreateComment(ctx context.Context, comment *models.Comment) error {
	return nil
}

func (s *Store) RetrieveComment(ctx context.Context, commentID ulid.ULID) (*models.Comment, error) {
	return nil, nil
}

func (s *Store) UpdateComment(ctx context.Context, comment *models.Comment) error {
	return nil
}

func (s *Store) DeleteComment(ctx context.Context, commentID ulid.ULID) error {
	return nil
}

func (s *Store) DeleteAllComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) error {
	return nil
}
