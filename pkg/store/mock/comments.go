package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Comment Transaction methods
//===========================================================================

func (t *Tx) CreateComment(comment *models.Comment) error {
	t.incCall("CreateComment")
	mustOn("OnCreateComment", t.OnCreateComment)
	return t.OnCreateComment(comment)
}

func (t *Tx) ListComments(objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error) {
	t.incCall("ListComments")
	mustOn("OnListComments", t.OnListComments)
	return t.OnListComments(objectID, objectType, page)
}

func (t *Tx) RetrieveComment(commentID ulid.ULID) (*models.Comment, error) {
	t.incCall("RetrieveComment")
	mustOn("OnRetrieveComment", t.OnRetrieveComment)
	return t.OnRetrieveComment(commentID)
}

func (t *Tx) UpdateComment(comment *models.Comment) error {
	t.incCall("UpdateComment")
	mustOn("OnUpdateComment", t.OnUpdateComment)
	return t.OnUpdateComment(comment)
}

func (t *Tx) DeleteComment(commentID ulid.ULID) error {
	t.incCall("DeleteComment")
	mustOn("OnDeleteComment", t.OnDeleteComment)
	return t.OnDeleteComment(commentID)
}

func (t *Tx) DeleteAllComments(objectID ulid.ULID, objectType enum.ContentType) error {
	t.incCall("DeleteAllComments")
	mustOn("OnDeleteAllComments", t.OnDeleteAllComments)
	return t.OnDeleteAllComments(objectID, objectType)
}

//===========================================================================
// Comment Store methods
//===========================================================================

func (s *Store) ListComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error) {
	s.incCall("ListComments")
	fn, _ := s.takeOn("OnListComments").(func(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error))
	mustOn("OnListComments", fn)
	return fn(ctx, objectID, objectType, page)
}

func (s *Store) CreateComment(ctx context.Context, comment *models.Comment) error {
	s.incCall("CreateComment")
	fn, _ := s.takeOn("OnCreateComment").(func(ctx context.Context, comment *models.Comment) error)
	mustOn("OnCreateComment", fn)
	return fn(ctx, comment)
}

func (s *Store) RetrieveComment(ctx context.Context, commentID ulid.ULID) (*models.Comment, error) {
	s.incCall("RetrieveComment")
	fn, _ := s.takeOn("OnRetrieveComment").(func(context.Context, ulid.ULID) (*models.Comment, error))
	mustOn("OnRetrieveComment", fn)
	return fn(ctx, commentID)
}

func (s *Store) UpdateComment(ctx context.Context, comment *models.Comment) error {
	s.incCall("UpdateComment")
	fn, _ := s.takeOn("OnUpdateComment").(func(ctx context.Context, comment *models.Comment) error)
	mustOn("OnUpdateComment", fn)
	return fn(ctx, comment)
}

func (s *Store) DeleteComment(ctx context.Context, commentID ulid.ULID) error {
	s.incCall("DeleteComment")
	fn, _ := s.takeOn("OnDeleteComment").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteComment", fn)
	return fn(ctx, commentID)
}

func (s *Store) DeleteAllComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) error {
	s.incCall("DeleteAllComments")
	fn, _ := s.takeOn("OnDeleteAllComments").(func(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) error)
	mustOn("OnDeleteAllComments", fn)
	return fn(ctx, objectID, objectType)
}
