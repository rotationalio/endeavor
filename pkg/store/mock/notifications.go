package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Notification Transaction methods
//===========================================================================

func (t *Tx) ListNotifications(recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error) {
	t.incCall("ListNotifications")
	mustOn("OnListNotifications", t.OnListNotifications)
	return t.OnListNotifications(recipientID, page)
}

func (t *Tx) CreateNotification(in *models.Notification) error {
	t.incCall("CreateNotification")
	mustOn("OnCreateNotification", t.OnCreateNotification)
	return t.OnCreateNotification(in)
}

func (t *Tx) RetrieveNotification(id ulid.ULID) (*models.Notification, error) {
	t.incCall("RetrieveNotification")
	mustOn("OnRetrieveNotification", t.OnRetrieveNotification)
	return t.OnRetrieveNotification(id)
}

func (t *Tx) UpdateNotification(in *models.Notification) error {
	t.incCall("UpdateNotification")
	mustOn("OnUpdateNotification", t.OnUpdateNotification)
	return t.OnUpdateNotification(in)
}

func (t *Tx) DeleteNotification(id ulid.ULID) error {
	t.incCall("DeleteNotification")
	mustOn("OnDeleteNotification", t.OnDeleteNotification)
	return t.OnDeleteNotification(id)
}

//===========================================================================
// Notification Store methods
//===========================================================================

func (s *Store) ListNotifications(ctx context.Context, recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error) {
	s.incCall("ListNotifications")
	fn, _ := s.takeOn("OnListNotifications").(func(ctx context.Context, recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error))
	mustOn("OnListNotifications", fn)
	return fn(ctx, recipientID, page)
}

func (s *Store) CreateNotification(ctx context.Context, in *models.Notification) error {
	s.incCall("CreateNotification")
	fn, _ := s.takeOn("OnCreateNotification").(func(context.Context, *models.Notification) error)
	mustOn("OnCreateNotification", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveNotification(ctx context.Context, id ulid.ULID) (*models.Notification, error) {
	s.incCall("RetrieveNotification")
	fn, _ := s.takeOn("OnRetrieveNotification").(func(context.Context, ulid.ULID) (*models.Notification, error))
	mustOn("OnRetrieveNotification", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateNotification(ctx context.Context, in *models.Notification) error {
	s.incCall("UpdateNotification")
	fn, _ := s.takeOn("OnUpdateNotification").(func(context.Context, *models.Notification) error)
	mustOn("OnUpdateNotification", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteNotification(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteNotification")
	fn, _ := s.takeOn("OnDeleteNotification").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteNotification", fn)
	return fn(ctx, id)
}
