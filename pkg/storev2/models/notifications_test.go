package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

// TestNotificationCRUDConformance verifies Notification satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestNotificationCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Notification]{
		Table:  "notifications",
		Create: suite.NewNotification,
		Update: suite.UpdateNotification,
	})
}

func TestNotification_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		notification := &Notification{
			Type:    enum.NotificationTypeReviewRequest,
			Title:   "Test Title",
			Message: "Test Message",
		}
		notification.Prepare(tidal.Create)
		suite.AssertBaseModelPrepared(t, &notification.BaseModel, tidal.Create)
		require.Equal(t, enum.NotificationTypeReviewRequest, notification.Type)
		require.Equal(t, "Test Title", notification.Title)
		require.Equal(t, "Test Message", notification.Message)
	})
	t.Run("Update", func(t *testing.T) {
		notification := &Notification{
			BaseModel: suite.MockBase,
			Type:      enum.NotificationTypeReviewRequest,
			Title:     "Test Title 2",
			Message:   "Test Message 2",
		}
		notification.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &notification.BaseModel, tidal.Update)
		require.Equal(t, enum.NotificationTypeReviewRequest, notification.Type)
		require.Equal(t, "Test Title 2", notification.Title)
		require.Equal(t, "Test Message 2", notification.Message)
	})
}

func TestNotification_ValidateInvalid(t *testing.T) {
	notification := &Notification{
		BaseModel: suite.MockBase,
		Title:     "Test Title",
		Message:   "Test Message",
	}
	require.ErrorIs(t, notification.Validate(tidal.Create), errors.ErrMissingNotificationType)
}
