package api_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Unit tests for APIv2 notification types.

//=============================================================================
// Notification Validation
//=============================================================================

// TestNotificationValidate verifies notification create and update validation rules.
func TestNotificationValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		n := &api.Notification{
			DTO: api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Recipient: &api.User{
				DTO:   api.DTO{ID: ulid.Make()},
				Name:  "John Doe",
				Email: "john.doe@example.com",
			},
			Type:        enum.NotificationTypeReviewRequest,
			Title:       "Review Request",
			Message:     "Review Request",
			Reference:   enum.NotificationReferenceExperiment,
			ReferenceID: ulid.Make(),
		}
		errtest.RequireValidationFields(t, n.Validate(http.MethodPost), "id", "created", "modified")
	})

	t.Run("create requires core fields", func(t *testing.T) {
		err := (&api.Notification{}).Validate(http.MethodPost)
		errtest.RequireValidationFields(t, err, "type", "title", "message", "reference", "reference_id", "recipient")
	})

	t.Run("update does not require associated fields", func(t *testing.T) {
		n := &api.Notification{
			Type:        enum.NotificationTypeReviewRequest,
			Title:       "Review Request",
			Message:     "Review Request",
			Reference:   enum.NotificationReferenceExperiment,
			ReferenceID: ulid.Make(),
		}
		require.NoError(t, n.Validate(http.MethodPut))
	})

	// TODO: Sender and Recipient validation
}

//=============================================================================
// Notification Conversions
//=============================================================================

// TestNotificationModelRoundTrip verifies store-to-API conversion and back for core notification fields.
func TestNotificationModelRoundTrip(t *testing.T) {
	store := &models.Notification{
		SenderID:    ulid.NullULID{ULID: ulid.Make(), Valid: true},
		RecipientID: ulid.Make(),
		Type:        enum.NotificationTypeReviewRequest,
		Title:       "Review Request",
		Message:     "Review Request",
	}
	store.ID = ulid.Make()
	store.Created = fields.TimeNow()
	store.Modified = store.Created

	out := api.NewNotification(store)
	require.Equal(t, store.ID, out.ID)
	require.Equal(t, store.Type, out.Type)
	require.Equal(t, store.Title, out.Title)
	require.Equal(t, store.Message, out.Message)
}

func TestNotificationModelRoundTripNullableFields(t *testing.T) {
	t.Run("Sender", func(t *testing.T) {
		store := &models.Notification{
			Type:    enum.NotificationTypeReviewRequest,
			Title:   "Review Request",
			Message: "Review Request",
		}
		store.ID = ulid.Make()
		store.Sender = &models.User{
			Name:  "John Doe",
			Email: "john.doe@example.com",
		}
		out := api.NewNotification(store)
		back, err := out.Model()
		require.NoError(t, err)
		require.True(t, store.Equal(back))
	})

	t.Run("Reference", func(t *testing.T) {
		store := &models.Notification{
			RecipientID: ulid.Make(),
			Type:        enum.NotificationTypeReviewRequest,
			Title:       "Review Request",
			Message:     "Review Request",
		}
		store.ID = ulid.Make()
		store.ReferenceType = enum.NullNotificationReference{NotificationReference: enum.NotificationReferenceExperiment, Valid: true}
		out := api.NewNotification(store)
		require.Equal(t, store.ReferenceType.NotificationReference, out.Reference)
	})

	t.Run("ReferenceID", func(t *testing.T) {
		store := &models.Notification{
			RecipientID: ulid.Make(),
			Type:        enum.NotificationTypeReviewRequest,
			Title:       "Review Request",
			Message:     "Review Request",
		}
		store.ID = ulid.Make()
		store.ReferenceID = ulid.NullULID{ULID: ulid.Make(), Valid: true}
		out := api.NewNotification(store)
		require.Equal(t, store.ReferenceID.ULID, out.ReferenceID)
	})
}

//=============================================================================
// Notification List Wrappers
//=============================================================================

// TestNotificationListWrapper verifies paginated notification list response construction.
func TestNotificationListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 1, Offset: 1}
	list := api.NewNotificationList([]*models.Notification{
		{RecipientID: ulid.Make(), Type: enum.NotificationTypeReviewRequest, Title: "Review Request", Message: "Review Request"},
	}, query)
	require.NotNil(t, list.Page)
	require.Equal(t, 1, list.Page.PageSize)
	require.Equal(t, 1, list.Page.Offset)
	require.Len(t, list.Notifications, 1)

	// TODO: Test notification counts
}
