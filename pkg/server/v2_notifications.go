package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// JSON-only APIv2 notification routes and handlers.

//=============================================================================
// Notification Handlers
//=============================================================================

// ListNotifications returns a paginated list of notifications.
func (s *Server) ListNotifications(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err         error
		recipientID ulid.ULID
		in          api.NotificationListQuery
		out         []*models.Notification
		queryFilter *filter.Filter
	)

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

	if out, err = s.storev2.ListNotifications(ctx, queryFilter); err != nil {
		return s.ReplyStoreError(err, "notification")
	}

	c.JSON(http.StatusOK, api.NewNotificationList(out, &in.PageQuery))
	return nil
}

// CreateNotification creates a new notification.
func (s *Server) CreateNotification(ctx context.Context, c *gin.Context) *errors.HTTPError {
	// TODO: Implement
	return nil
}

// RetrieveNotification returns a single notification by ID.
func (s *Server) RetrieveNotification(ctx context.Context, c *gin.Context) *errors.HTTPError {
	// TODO: Implement
	return nil
}

// UpdateNotification updates an existing notification.
func (s *Server) UpdateNotification(ctx context.Context, c *gin.Context) *errors.HTTPError {
	// TODO: Implement
	return nil
}

// UpdateNotificationRead updates the read status of a notification.
func (s *Server) UpdateNotificationRead(ctx context.Context, c *gin.Context) *errors.HTTPError {
	// TODO: Implement
	return nil
}

// DeleteNotification deletes a notification by ID.
func (s *Server) DeleteNotification(ctx context.Context, c *gin.Context) *errors.HTTPError {
	// TODO: Implement
	return nil
}
