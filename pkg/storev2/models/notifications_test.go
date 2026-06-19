package models_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestNotificationCRUDConformance verifies Notification satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestNotificationCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Notification]{
		Table: "notifications",
		Create: func() *Notification {
			suffix := ulid.MakeSecure().String()
			email := fmt.Sprintf("notification+%s@example.com", suffix)
			user := s.insertUser("Test User", email)
			agent := s.insertAgent(fmt.Sprintf("Test Agent %s", suffix), "Test Description")

			return &Notification{
				RecipientID:   user.ID,
				Type:          enum.NotificationTypeReviewRequest,
				Title:         fmt.Sprintf("Test Title %s", suffix),
				Message:       fmt.Sprintf("Test Message %s", suffix),
				ReferenceType: enum.NullNotificationReference{NotificationReference: enum.NotificationReferenceAgent, Valid: !agent.ID.IsZero()},
				ReferenceID:   ulid.NullULID{ULID: agent.ID, Valid: !agent.ID.IsZero()},
			}
		},
		Update: func(n *Notification) {
			n.Title = "Test Title 2"
			n.Message = "Test Message 2"
		},
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan, tsuite.CRUDRoundTrip},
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
		assertBaseModelPrepared(t, &notification.BaseModel, tidal.Create)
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
		assertBaseModelPrepared(t, &notification.BaseModel, tidal.Update)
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
