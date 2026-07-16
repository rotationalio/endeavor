package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// NotificationStore
//===========================================================================

const (
	ListNotifications    = "ListNotifications"
	MarkAllNotifications = "MarkAllNotifications"
	CreateNotification   = "CreateNotification"
	RetrieveNotification = "RetrieveNotification"
	UpdateNotification   = "UpdateNotification"
	DeleteNotification   = "DeleteNotification"
)

func (s *Store) ListNotifications(filter filter.ListFilter) (tidal.Cursor[*models.Notification], error) {
	if s.OnListNotifications != nil {
		s.calls[ListNotifications]++
		return s.OnListNotifications(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListNotifications))
}

func (s *Store) MarkAllNotifications(recipientID ulid.ULID, isRead bool) (sql.Result, error) {
	if s.OnMarkAllNotifications != nil {
		s.calls[MarkAllNotifications]++
		return s.OnMarkAllNotifications(recipientID, isRead)
	}
	panic(errors.Fmt("%s callback is not mocked", MarkAllNotifications))
}

func (s *Store) CreateNotification(notification *models.Notification) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateNotification != nil {
		s.calls[CreateNotification]++
		return s.OnCreateNotification(notification)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateNotification))
}

func (s *Store) RetrieveNotification(id ulid.ULID) (*models.Notification, error) {
	if s.OnRetrieveNotification != nil {
		s.calls[RetrieveNotification]++
		return s.OnRetrieveNotification(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveNotification))
}

func (s *Store) UpdateNotification(notification *models.Notification) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateNotification != nil {
		s.calls[UpdateNotification]++
		return s.OnUpdateNotification(notification)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateNotification))
}

func (s *Store) DeleteNotification(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteNotification != nil {
		s.calls[DeleteNotification]++
		return s.OnDeleteNotification(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteNotification))
}
