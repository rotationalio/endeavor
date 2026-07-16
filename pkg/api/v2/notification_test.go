package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Unit tests for APIv2 notification types.

//=============================================================================
// Notification Conversions
//=============================================================================

// TestNotificationModelConversion verifies store-to-API conversion for core notification fields.
func TestNotificationModelConversion(t *testing.T) {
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
