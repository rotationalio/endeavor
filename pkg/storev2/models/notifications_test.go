package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

// TODO: Add NotificationCRUDConformance test

func TestNotification_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		notification := &Notification{
			Type:    enum.NotificationTypeReviewRequest,
			Title:   "Test Title",
			Message: "Test Message",
		}
		notification.Prepare(tidal.Create)
		AssertBaseModelPrepared(t, &notification.BaseModel, tidal.Create)
		require.Equal(t, enum.NotificationTypeReviewRequest, notification.Type)
		require.Equal(t, "Test Title", notification.Title)
		require.Equal(t, "Test Message", notification.Message)
	})
	t.Run("Update", func(t *testing.T) {
		notification := &Notification{
			BaseModel: mvBase,
			Type:      enum.NotificationTypeReviewRequest,
			Title:     "Test Title 2",
			Message:   "Test Message 2",
		}
		notification.Prepare(tidal.Update)
		AssertBaseModelPrepared(t, &notification.BaseModel, tidal.Update)
		require.Equal(t, enum.NotificationTypeReviewRequest, notification.Type)
		require.Equal(t, "Test Title 2", notification.Title)
		require.Equal(t, "Test Message 2", notification.Message)
	})
}

func TestNotification_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		notification := &Notification{
			BaseModel: mvBase,
			Type:      enum.NotificationTypeReviewRequest,
			Title:     "Test Title",
			Message:   "Test Message",
		}
		require.NoError(t, notification.Validate(tidal.Create))
	})
	t.Run("MissingType", func(t *testing.T) {
		notification := &Notification{
			BaseModel: mvBase,
			Title:     "Test Title",
			Message:   "Test Message",
		}
		require.Error(t, notification.Validate(tidal.Create), errors.ErrMissingNotificationType)
	})
}
