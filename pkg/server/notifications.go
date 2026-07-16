package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Notification Handlers
//=============================================================================

// ListNotifications returns a paginated list of notifications.
func (s *Server) ListNotifications(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err           error
		recipientID   ulid.ULID
		in            api.NotificationListQuery
		notifications []*models.Notification
		queryFilter   *filter.Filter
		out           *api.NotificationList
	)

	if !htmx.IsHTMXRequest(c) {
		return api.Error(http.StatusNotAcceptable, ErrHTMXOnly, "request not an HTMX request")
	}

	// Parse URL parameters from the input request.
	if err = c.ShouldBindQuery(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse notification list query")
	}

	// Parse recipient ID from URL parameters.
	if recipientID, err = ulid.Parse(in.RecipientID); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse recipient ID")
	}

	// Filter by recipient ID.
	queryFilter = in.Filter(DefaultListOrder)
	if !recipientID.IsZero() {
		queryFilter = queryFilter.Where("recipient_id", filter.Eq, recipientID)
	}

	if notifications, err = s.store.ListNotifications(ctx, queryFilter); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	out = api.NewNotificationList(notifications, &in.PageQuery)

	c.HTML(http.StatusOK, "components/notifications/partials/list.html", scene.New(c).WithAPIData(out))
	return nil
}

// CreateNotification creates a new notification.
// TODO: can the user create notifications via the API? If not, this needs to be removed along with the Validate() method.
func (s *Server) CreateNotification(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err          error
		in           *api.Notification
		notification *models.Notification
	)

	// Bind request body to the notification model.
	in = &api.Notification{}
	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse notification data")
	}

	// Validate the notification request.
	if err = in.Validate(http.MethodPost); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate notification data")
	}

	// Convert the API type to the notification database model.
	if notification, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process notification data")
	}

	// Create the notification in the store.
	if err = s.store.CreateNotification(ctx, notification); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	if htmx.TriggerCreateEvent(c, htmx.HTMXNotification) {
		return nil
	}

	c.JSON(http.StatusCreated, api.NewNotification(notification))
	return nil
}

// RetrieveNotification returns a single notification by ID.
func (s *Server) RetrieveNotification(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		id           ulid.ULID
		notification *models.Notification
	)

	// Parse notification ID from URL parameters.
	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Retrieve the notification from the store.
	if notification, err = s.store.RetrieveNotification(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	c.JSON(http.StatusOK, api.NewNotification(notification))
	return nil
}

// UpdateNotification updates an existing notification.
// TODO: users can only mark notifications as read via the API, and users can't mark other people's notifications as read, correct?
// If so, this should be a PATCH endpoint, and we should do a check to make sure the user is the one marking the notification as read.
func (s *Server) UpdateNotification(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		id           ulid.ULID
		in           *api.Notification
		notification *models.Notification
	)

	// Parse notification ID from URL parameters.
	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Bind request body to the notification model.
	in = &api.Notification{}
	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse notification data")
	}

	// Validate the notification request.
	if err = in.Validate(http.MethodPut); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate notification data")
	}

	// Convert the API type to the notification database model.
	in.ID = id
	if notification, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process notification data")
	}

	// Retrieve the notification from the store.
	if err = s.store.UpdateNotification(ctx, notification); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	if htmx.TriggerUpdateEvent(c, htmx.HTMXNotification) {
		return nil
	}

	c.JSON(http.StatusOK, api.NewNotification(notification))
	return nil
}

// UpdateNotificationRead updates the read status of a notification.
// TODO: if this is the only way to mark notifications as read, we should remove the UpdateNotification() method.
func (s *Server) UpdateNotificationRead(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		id           ulid.ULID
		in           *api.NotificationReadRequest
		notification *models.Notification
	)

	// Parse notification ID from URL parameters.
	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Bind request body to the notification read request model.
	in = &api.NotificationReadRequest{}
	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse notification read request")
	}

	// Retrieve the notification from the store.
	if notification, err = s.store.RetrieveNotification(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	// Update the notification read status.
	notification.IsRead = in.IsRead

	// Update the notification in the store.
	if err = s.store.UpdateNotification(ctx, notification); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	if htmx.TriggerUpdateEvent(c, htmx.HTMXNotification) {
		return nil
	}

	c.JSON(http.StatusOK, api.NewNotification(notification))
	return nil
}

// DeleteNotification deletes a notification by ID.
func (s *Server) DeleteNotification(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse notification ID from URL parameters.
	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Delete the notification from the store.
	if err = s.store.DeleteNotification(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Notification)
	}

	if htmx.TriggerDeleteEvent(c, htmx.HTMXNotification) {
		return nil
	}

	c.Status(http.StatusNoContent)
	return nil
}
