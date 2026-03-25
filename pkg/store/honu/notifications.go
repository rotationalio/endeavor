package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Notification Transaction Methods
//===========================================================================

func (t *Tx) ListNotifications(ulid.ULID, *models.ULIDCursor) (*models.NotificationPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateNotification(*models.Notification) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveNotification(ulid.ULID) (*models.Notification, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateNotification(*models.Notification) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteNotification(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Notification Store Methods
//===========================================================================

func (s *Store) ListNotifications(context.Context, ulid.ULID, *models.ULIDCursor) (*models.NotificationPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateNotification(context.Context, *models.Notification) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveNotification(context.Context, ulid.ULID) (*models.Notification, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateNotification(context.Context, *models.Notification) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteNotification(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
