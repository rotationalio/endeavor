package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Notification Transaction Methods
//===========================================================================

func (t *Tx) ListNotifications(ulid.ULID, *models.ULIDCursor) (*models.NotificationPage, error) {
	return nil, nil
}

func (t *Tx) CreateNotification(*models.Notification) error {
	return nil
}

func (t *Tx) RetrieveNotification(ulid.ULID) (*models.Notification, error) {
	return nil, nil
}

func (t *Tx) UpdateNotification(*models.Notification) error {
	return nil
}

func (t *Tx) DeleteNotification(ulid.ULID) error {
	return nil
}

//===========================================================================
// Notification Store Methods
//===========================================================================

func (s *Store) ListNotifications(context.Context, ulid.ULID, *models.ULIDCursor) (*models.NotificationPage, error) {
	return nil, nil
}

func (s *Store) CreateNotification(context.Context, *models.Notification) error {
	return nil
}

func (s *Store) RetrieveNotification(context.Context, ulid.ULID) (*models.Notification, error) {
	return nil, nil
}

func (s *Store) UpdateNotification(context.Context, *models.Notification) error {
	return nil
}

func (s *Store) DeleteNotification(context.Context, ulid.ULID) error {
	return nil
}
