package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Comment Transaction methods
//===========================================================================

func (t *Tx) CreateComment(comment *models.Comment) error {
	mustOn("OnCreateComment", t.OnCreateComment)
	return t.OnCreateComment(comment)
}

func (t *Tx) ListComments(objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error) {
	mustOn("OnListComments", t.OnListComments)
	return t.OnListComments(objectID, objectType, page)
}

func (t *Tx) RetrieveComment(commentID ulid.ULID) (*models.Comment, error) {
	mustOn("OnRetrieveComment", t.OnRetrieveComment)
	return t.OnRetrieveComment(commentID)
}

func (t *Tx) UpdateComment(comment *models.Comment) error {
	mustOn("OnUpdateComment", t.OnUpdateComment)
	return t.OnUpdateComment(comment)
}

func (t *Tx) DeleteComment(commentID ulid.ULID) error {
	mustOn("OnDeleteComment", t.OnDeleteComment)
	return t.OnDeleteComment(commentID)
}

func (t *Tx) DeleteAllComments(objectID ulid.ULID, objectType enum.ContentType) error {
	mustOn("OnDeleteAllComments", t.OnDeleteAllComments)
	return t.OnDeleteAllComments(objectID, objectType)
}

//===========================================================================
// Comment Store methods
//===========================================================================

func (s *Store) ListComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error) {
	mustOn("OnListComments", s.OnListComments)
	return s.OnListComments(ctx, objectID, objectType, page)
}

func (s *Store) CreateComment(ctx context.Context, comment *models.Comment) error {
	mustOn("OnCreateComment", s.OnCreateComment)
	return s.OnCreateComment(ctx, comment)
}

func (s *Store) RetrieveComment(ctx context.Context, commentID ulid.ULID) (*models.Comment, error) {
	mustOn("OnRetrieveComment", s.OnRetrieveComment)
	return s.OnRetrieveComment(ctx, commentID)
}

func (s *Store) UpdateComment(ctx context.Context, comment *models.Comment) error {
	mustOn("OnUpdateComment", s.OnUpdateComment)
	return s.OnUpdateComment(ctx, comment)
}

func (s *Store) DeleteComment(ctx context.Context, commentID ulid.ULID) error {
	mustOn("OnDeleteComment", s.OnDeleteComment)
	return s.OnDeleteComment(ctx, commentID)
}

func (s *Store) DeleteAllComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) error {
	mustOn("OnDeleteAllComments", s.OnDeleteAllComments)
	return s.OnDeleteAllComments(ctx, objectID, objectType)
}
