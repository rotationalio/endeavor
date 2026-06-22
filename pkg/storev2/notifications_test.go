package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Notification
//=============================================================================

// TestNotificationCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestNotificationCRUDRoundTrip() {
	ctx := s.Context()

	notification := suite.NewNotification()
	require.NoError(s.T(), s.Store.CreateNotification(ctx, notification))
	require.False(s.T(), notification.ID.IsZero())

	rows, err := s.Store.ListNotifications(ctx, (&filter.Filter{}).Where("id", filter.Eq, notification.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), enum.NotificationTypeReviewRequest, rows[0].Type)

	retrieved, err := s.Store.RetrieveNotification(ctx, notification.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), notification.Title, retrieved.Title)

	suite.UpdateNotification(retrieved)
	require.NoError(s.T(), s.Store.UpdateNotification(ctx, retrieved))

	updated, err := s.Store.RetrieveNotification(ctx, notification.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), updated.IsRead)

	require.NoError(s.T(), s.Store.DeleteNotification(ctx, notification.ID))

	_, err = s.Store.RetrieveNotification(ctx, notification.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestNotificationMissingReference verifies create rejects missing foreign keys.
func (s *storeSuite) TestNotificationMissingReference() {
	ctx := s.Context()
	t := s.T()

	s.Run("missing recipient", func() {
		notification := suite.NewNotification()
		notification.RecipientID = ulid.MakeSecure()
		require.ErrorIs(t, s.Store.CreateNotification(ctx, notification), terrors.ErrMissingReference)
	})

	s.Run("missing sender", func() {
		notification := suite.NewNotification()
		notification.SenderID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
		require.ErrorIs(t, s.Store.CreateNotification(ctx, notification), terrors.ErrMissingReference)
	})
}

// TestNotificationUpdatePreservesFields verifies update only mutates is_read.
func (s *storeSuite) TestNotificationUpdatePreservesFields() {
	ctx := s.Context()

	notification := suite.NewNotification()
	require.NoError(s.T(), s.Store.CreateNotification(ctx, notification))

	retrieved, err := s.Store.RetrieveNotification(ctx, notification.ID)
	require.NoError(s.T(), err)

	retrieved.RecipientID = ulid.MakeSecure()
	retrieved.Type = enum.NotificationTypeReviewAccepted
	retrieved.Title = "changed"
	retrieved.Message = "changed"
	suite.UpdateNotification(retrieved)
	require.NoError(s.T(), s.Store.UpdateNotification(ctx, retrieved))

	updated, err := s.Store.RetrieveNotification(ctx, notification.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.UserBID, updated.RecipientID)
	require.Equal(s.T(), enum.NotificationTypeReviewRequest, updated.Type)
	require.Equal(s.T(), "Test Title", updated.Title)
	require.Equal(s.T(), "Test Message", updated.Message)
	require.True(s.T(), updated.IsRead)
}

// TestNotificationListByRecipient verifies list filters by recipient_id.
func (s *storeSuite) TestNotificationListByRecipient() {
	ctx := s.Context()
	t := s.T()

	// Must match suite/testdata/*/list_notifications_by_recipient.sql.
	unreadID, _ := ulid.UUID("00000000-0000-4000-8000-00000000004f")
	readID, _ := ulid.UUID("00000000-0000-4000-8000-000000000050")
	decoyID, _ := ulid.UUID("00000000-0000-4000-8000-000000000051")

	require.NoError(t, suite.ApplyFixture(ctx, s.DB, s.DSN().Provider, "list_notifications_by_recipient.sql"))

	rows, err := s.Store.ListNotifications(ctx, (&filter.Filter{}).Where("recipient_id", filter.Eq, suite.UserBID))
	require.NoError(t, err)
	require.Len(t, rows, 2)

	var foundUnread, foundRead bool
	for _, row := range rows {
		require.Equal(t, suite.UserBID, row.RecipientID)
		require.NotEqual(t, decoyID, row.ID)
		if row.ID == unreadID {
			foundUnread = true
			require.False(t, row.IsRead)
		}
		if row.ID == readID {
			foundRead = true
			require.True(t, row.IsRead)
		}
	}
	require.True(t, foundUnread)
	require.True(t, foundRead)
}
