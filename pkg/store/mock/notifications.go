package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Notification Transaction methods
//===========================================================================

func (t *Tx) ListNotifications(recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error) {
	mustOn("OnListNotifications", t.OnListNotifications)
	return t.OnListNotifications(recipientID, page)
}

func (t *Tx) CreateNotification(in *models.Notification) error {
	mustOn("OnCreateNotification", t.OnCreateNotification)
	return t.OnCreateNotification(in)
}

func (t *Tx) RetrieveNotification(id ulid.ULID) (*models.Notification, error) {
	mustOn("OnRetrieveNotification", t.OnRetrieveNotification)
	return t.OnRetrieveNotification(id)
}

func (t *Tx) UpdateNotification(in *models.Notification) error {
	mustOn("OnUpdateNotification", t.OnUpdateNotification)
	return t.OnUpdateNotification(in)
}

func (t *Tx) DeleteNotification(id ulid.ULID) error {
	mustOn("OnDeleteNotification", t.OnDeleteNotification)
	return t.OnDeleteNotification(id)
}

//===========================================================================
// Notification Store methods
//===========================================================================

func (s *Store) ListNotifications(ctx context.Context, recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error) {
	mustOn("OnListNotifications", s.OnListNotifications)
	return s.OnListNotifications(ctx, recipientID, page)
}

func (s *Store) CreateNotification(ctx context.Context, in *models.Notification) error {
	mustOn("OnCreateNotification", s.OnCreateNotification)
	return s.OnCreateNotification(ctx, in)
}

func (s *Store) RetrieveNotification(ctx context.Context, id ulid.ULID) (*models.Notification, error) {
	mustOn("OnRetrieveNotification", s.OnRetrieveNotification)
	return s.OnRetrieveNotification(ctx, id)
}

func (s *Store) UpdateNotification(ctx context.Context, in *models.Notification) error {
	mustOn("OnUpdateNotification", s.OnUpdateNotification)
	return s.OnUpdateNotification(ctx, in)
}

func (s *Store) DeleteNotification(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteNotification", s.OnDeleteNotification)
	return s.OnDeleteNotification(ctx, id)
}
