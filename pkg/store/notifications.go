package store

// Implements store and transaction operations for the Notification model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	markAllNotificationsSQL = "UPDATE notifications SET is_read=:is_read WHERE recipient_id=:recipient_id"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListNotifications(filter filter.ListFilter) (tidal.Cursor[*models.Notification], error) {
	if b, ok := tx.Tx.(NotificationStore); ok {
		return b.ListNotifications(filter)
	}
	return crud.Notifications.List(tx.Tx, filter)
}

func (tx *Txn) MarkAllNotifications(recipientID ulid.ULID, isRead bool) (sql.Result, error) {
	if b, ok := tx.Tx.(NotificationStore); ok {
		return b.MarkAllNotifications(recipientID, isRead)
	}
	return tx.Exec(markAllNotificationsSQL, sql.Named("recipient_id", recipientID), sql.Named("is_read", isRead))
}

func (tx *Txn) CreateNotification(notification *models.Notification) (sql.Result, error) {
	if b, ok := tx.Tx.(NotificationStore); ok {
		return b.CreateNotification(notification)
	}
	return crud.Notifications.Create(tx.Tx, notification)
}

func (tx *Txn) RetrieveNotification(id ulid.ULID) (*models.Notification, error) {
	if b, ok := tx.Tx.(NotificationStore); ok {
		return b.RetrieveNotification(id)
	}
	return crud.Notifications.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateNotification(notification *models.Notification) error {
	if b, ok := tx.Tx.(NotificationStore); ok {
		return b.UpdateNotification(notification)
	}
	return crud.Notifications.Update(tx.Tx, notification)
}

func (tx *Txn) DeleteNotification(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(NotificationStore); ok {
		return b.DeleteNotification(id)
	}
	return crud.Notifications.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListNotifications(ctx context.Context, filter filter.ListFilter) (out []*models.Notification, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Notification]
		if cursor, terr = tx.ListNotifications(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) MarkAllNotifications(ctx context.Context, recipientID ulid.ULID, isRead bool) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.MarkAllNotifications(recipientID, isRead)
		return err
	})
}

func (s *Store) CreateNotification(ctx context.Context, notification *models.Notification) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateNotification(notification)
		return err
	})
}

func (s *Store) RetrieveNotification(ctx context.Context, id ulid.ULID) (notification *models.Notification, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		notification, terr = tx.RetrieveNotification(id)
		return terr
	})
	return notification, err
}

func (s *Store) UpdateNotification(ctx context.Context, notification *models.Notification) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateNotification(notification)
	})
}

func (s *Store) DeleteNotification(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteNotification(id)
		return err
	})
}
