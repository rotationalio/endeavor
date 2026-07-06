package server_test

import (
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Notification Fixtures
//=============================================================================

var notificationCreateOmit = []string{"id", "created", "modified"}

// sampleNotificationPayload returns a unique POST /v2/notifications body from storev2 suite fixtures.
func sampleNotificationPayload() map[string]any {
	return mustCreatePayload(api.NewNotification(storesuite.NewNotification()), notificationCreateOmit...)
}

// notificationUpdatePayload returns a minimal valid notification PUT body.
func notificationUpdatePayload(title, message string, recipientType enum.NotificationType, referenceType enum.NotificationReference) map[string]any {
	return map[string]any{
		"title":     title,
		"message":   message,
		"type":      recipientType,
		"reference": referenceType,
	}
}

//=============================================================================
// Notification CRUD
//=============================================================================

// TestV2NotificationsCRUD verifies create, retrieve, list, update, and delete for /v2/notifications.
func (s *v2APISuite) TestV2NotificationsCRUD() {
	// Create related objects
	sender := s.createUserViaAPI("sender@example.com")
	recipient := s.createUserViaAPI("recipient@example.com")

	var created api.Notification
	s.Run("Create", func() {
		payload := sampleNotificationPayload()
		payload["sender"] = sender
		payload["recipient"] = recipient
		rec := s.Request(http.MethodPost, "/v2/notifications", payload)
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
	})

	s.Run("Retrieve", func() {
		rec := s.Request(http.MethodGet, "/v2/notifications/"+created.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
		var retrieved api.Notification
		s.DecodeJSON(rec, &retrieved)
		s.Equal(created.ID, retrieved.ID)
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/notifications", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.NotificationList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Len(list.Notifications, 1)
	})

	s.Run("Update", func() {
		payload := notificationUpdatePayload(
			"Updated Notification", created.Message, created.Type, created.Reference,
		)
		rec := s.Request(http.MethodPut, "/v2/notifications/"+created.ID.String(), payload)
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("UpdateRead", func() {
		rec := s.Request(http.MethodPatch, "/v2/notifications/"+created.ID.String()+"/read", api.NotificationReadRequest{
			IsRead: true,
		})
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, "/v2/notifications/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)
	})
}

//=============================================================================
// Notification Errors
//=============================================================================

// TestV2NotificationsErrors verifies notification validation, conflict, and parse error responses.
func (s *v2APISuite) TestV2NotificationsErrors() {
	s.Run("MalformedULID", func() {
		badPath := "/v2/notifications/not-a-ulid"
		for _, tc := range []struct {
			name   string
			method string
			body   any
		}{
			{"GET", http.MethodGet, nil},
			{"PUT", http.MethodPut, map[string]any{"title": "x"}},
			{"DELETE", http.MethodDelete, nil},
		} {
			s.Run(tc.name, func() {
				rec := s.Request(tc.method, badPath, tc.body)
				s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
			})
		}
	})

	s.Run("Validation", func() {
		rec := s.Request(http.MethodPost, "/v2/notifications", map[string]any{"title": "only-title"})
		s.AssertValidationDetail(rec, 5)
	})

	s.Run("UpdateNotFound", func() {
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/notifications/"+missing.String(), notificationUpdatePayload(
			"Ghost", "https://api.example.com", enum.NotificationTypeReviewAccepted, enum.NotificationReferenceExperiment,
		))
		s.AssertAPIError(rec, http.StatusNotFound, "notification not found")
	})

	s.Run("RetrieveNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/notifications/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "notification not found")
	})
}
