package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Notification Handlers
//=============================================================================

// ListNotifications returns a paginated list of notifications for the logged in user.
// This is an HTMX-only endpoint so no JSON output is returned.
func (s *Server) ListNotifications(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err         error
		userID      ulid.ULID
		claims      *auth.Claims
		subjectType auth.SubjectType
		in          api.NotificationListQuery
		out         []*models.Notification
		query       *filter.Filter
	)

	// Get the authentication claims to determine the user identity.
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Get the user ID from the claims. If no ID is specified or the subject type is
	// not a user (e.g. an API Key) then return an unauthorized error.
	if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Parse URL parameters from the input request.
	if err = c.ShouldBindQuery(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse notification list query")
	}

	// Filter by recipient ID.
	query = in.Filter(DefaultListOrder).Where("recipient_id", filter.Eq, userID)
	if out, err = s.store.ListNotifications(ctx, query); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	// Render the notifications list partial.
	c.HTML(
		http.StatusOK,
		"components/notifications/partials/list.html",
		scene.New(c).WithAPIData(api.NewNotificationList(out, &in.PageQuery)),
	)
	return nil
}

// MarkAllNotifications marks all notifications as read or unread for the logged in user.
// This is an HTMX-only endpoint so no JSON output is returned.
func (s *Server) MarkAllNotifications(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err         error
		userID      ulid.ULID
		claims      *auth.Claims
		subjectType auth.SubjectType
		in          api.MarkNotification
	)

	// Get the authentication claims to determine the user identity.
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Get the user ID from the claims. If no ID is specified or the subject type is
	// not a user (e.g. an API Key) then return an unauthorized error.
	if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Parse the input request.
	if err = c.ShouldBindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse mark notification request")
	}

	// Execute the mark all notifications operation on the database.
	if err = s.store.MarkAllNotifications(ctx, userID, in.MarkRead); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	// Set an HTMX event to refresh the notifications list.
	htmx.TriggerUpdateEvent(c, resource.Notification)
	return nil
}

// RetrieveNotification returns a single notification by ID. If the notification does
// not belong to the logged in user a 404 error is returned. This is an HTMX-only endpoint
// so no JSON output is returned.
func (s *Server) RetrieveNotification(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		id           ulid.ULID
		claims       *auth.Claims
		subjectType  auth.SubjectType
		userID       ulid.ULID
		notification *models.Notification
	)

	// Get the authentication claims to determine the user identity.
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Get the user ID from the claims. If no ID is specified or the subject type is
	// not a user (e.g. an API Key) then return an unauthorized error.
	if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Parse notification ID from URL parameters.
	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Retrieve the notification from the store.
	if notification, err = s.store.RetrieveNotification(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	// If the notification does not belong to the logged in user a 404 error is returned.
	if notification.RecipientID != userID {
		return api.Error(http.StatusNotFound, errors.ErrNotFound, "notification not found")
	}

	// Render the notification detail partial.
	c.HTML(
		http.StatusOK,
		"components/notifications/partials/detail.html",
		scene.New(c).WithAPIData(api.NewNotification(notification)),
	)
	return nil
}

// MarkNotification marks a notification as read or unread for the logged in user.
// If the notification does not belong to the logged in user a 404 error is returned.
// This is an HTMX-only endpoint so no JSON output is returned.
func (s *Server) MarkNotification(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		id           ulid.ULID
		userID       ulid.ULID
		claims       *auth.Claims
		subjectType  auth.SubjectType
		in           api.MarkNotification
		notification *models.Notification
	)

	// Get the authentication claims to determine the user identity.
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Get the user ID from the claims. If no ID is specified or the subject type is
	// not a user (e.g. an API Key) then return an unauthorized error.
	if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Parse notification ID from URL parameters.
	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Parse the input request.
	if err = c.ShouldBindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse mark notification request")
	}

	// Mark notification as read or unread.
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if notification, err = tx.RetrieveNotification(id); err != nil {
			return err
		}

		// If the notification does not belong to the logged in user a 404 error is returned.
		if notification.RecipientID != userID {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "notification not found")
		}

		// Update the notification with the new read status.
		notification.IsRead = in.MarkRead
		return tx.UpdateNotification(notification)
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.Notification)
		}
	}

	// Set an HTMX event to refresh the notifications list.
	htmx.TriggerUpdateEvent(c, resource.Notification)
	return nil
}

// DeleteNotification deletes a notification by ID. If the notification does not belong
// to the logged in user a 404 error is returned. This is an HTMX-only endpoint so no
// JSON output is returned.
func (s *Server) DeleteNotification(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		id           ulid.ULID
		claims       *auth.Claims
		subjectType  auth.SubjectType
		userID       ulid.ULID
		notification *models.Notification
	)

	// Get the authentication claims to determine the user identity.
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Get the user ID from the claims. If no ID is specified or the subject type is
	// not a user (e.g. an API Key) then return an unauthorized error.
	if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Parse notification ID from URL parameters.
	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Retrieve the notification from the store.
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if notification, err = tx.RetrieveNotification(id); err != nil {
			return err
		}

		// If the notification does not belong to the logged in user a 404 error is returned.
		if notification.RecipientID != userID {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "notification not found")
		}

		_, err = tx.DeleteNotification(id)
		return err
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.Notification)
		}
	}

	if htmx.TriggerDeleteEvent(c, resource.Notification) {
		return nil
	}

	c.Status(http.StatusNoContent)
	return nil
}
