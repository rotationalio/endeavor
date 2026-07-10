package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListNotificationsV1(c *gin.Context) {
	var (
		err         error
		recipientID ulid.ULID
		in          api.NotificationListQuery
		out         *api.NotificationList
		cursor      *models.ULIDCursor
		page        *models.NotificationPage
	)

	ctx, _, spanEnd := newSpan(c, "api.listNotifications")
	defer func() { spanEnd("listed notifications", err) }()

	// Parse URL parameters from the input request.
	if err = c.ShouldBindQuery(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse notification list query"))
		return
	}

	// Parse recipient ID from URL parameters.
	if recipientID, err = ulid.Parse(in.RecipientID); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse recipient ID"))
		return
	}

	// Get cursor for pagination requests.
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error("could not parse notification list query"))
		return
	}

	// Fetch list of notifications from the store.
	if page, err = s.store.ListNotifications(ctx, recipientID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list notifications"))
		return
	}

	// Convert notifications page to an API response.
	if out, err = api.NewNotificationList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process notification list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "components/notifications/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateNotificationV1(c *gin.Context) {
	var (
		err          error
		in           *api.Notification
		notification *models.Notification
		out          *api.Notification
	)

	ctx, _, spanEnd := newSpan(c, "api.createNotifications")
	defer func() { spanEnd("created notification", err) }()

	// Bind request body to the notification model.
	in = &api.Notification{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse notification data"))
		return
	}

	// Validate the notification request.
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API type to the notification database model.
	if notification, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("invalid notification data"))
		return
	}

	// Create the notification in the store.
	if err = s.store.CreateNotification(ctx, notification); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("notification already exists"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create notification"))
		return
	}

	// Convert notification to API type.
	if out, err = api.NewNotification(notification); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process create notification request"))
		return
	}

	// Send HTMX create event.
	if htmx.TriggerCreateEvent(c, htmx.HTMXNotification) {
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) RetrieveNotificationV1(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.retrieveNotifications")
	defer func() { spanEnd("retrieved notification", err) }()

	// Parse notification from the URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("notification not found"))
		return
	}

	span.SetAttributes(attrs.ULID(resource.Notification, id))

	out, herr := s.retrieveNotificationV1(ctx, c, id)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/notifications/single.html",
		HTMLData: out,
	})
}

func (s *Server) retrieveNotificationV1(ctx context.Context, _ *gin.Context, id ulid.ULID) (out *api.Notification, _ *errors.HTTPError) {
	var (
		err          error
		notification *models.Notification
	)

	// Fetch notification from the store.
	if notification, err = s.store.RetrieveNotification(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return nil, &errors.HTTPError{
				Status: http.StatusNotFound,
				Reply:  api.Error("notification not found"),
			}
		}
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not retrieve notification"),
		}
	}

	if out, err = api.NewNotification(notification); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not process notification data"),
		}
	}

	return out, nil
}

func (s *Server) UpdateNotificationV1(c *gin.Context) {
	var (
		err          error
		id           ulid.ULID
		in           *api.Notification
		notification *models.Notification
		out          *api.Notification
	)

	ctx, span, spanEnd := newSpan(c, "api.updateNotifications")
	defer func() { spanEnd("updated notification", err) }()

	// Parse notification id from URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("notification not found"))
		return
	}

	span.SetAttributes(attrs.ULID(resource.Notification, id))

	// Bind request body to the notification model.
	in = &api.Notification{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse notification data"))
		return
	}

	// Verify ID in the request matches the URL parameter.
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the notification data.
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert API type to the notification database model.
	if notification, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("invalid notification data"))
		return
	}

	// Update the notification in the store.
	if err = s.store.UpdateNotification(ctx, notification); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("notification not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update notification"))
		return
	}

	// Convert the notification to the API type.
	if out, err = api.NewNotification(notification); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated notification"))
		return
	}

	if htmx.TriggerUpdateEvent(c, htmx.HTMXNotification) {
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) UpdateNotificationReadV1(c *gin.Context) {
	var (
		err          error
		id           ulid.ULID
		in           *api.NotificationReadRequest
		notification *models.Notification
		out          *api.Notification
	)

	ctx, span, spanEnd := newSpan(c, "api.updateNotificationRead")
	defer func() { spanEnd("updated notification read", err) }()

	// Parse notification id from URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("notification not found"))
		return
	}

	span.SetAttributes(attrs.ULID(resource.Notification, id))

	// Bind request body to the notification read request model.
	in = &api.NotificationReadRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse notification read request"))
		return
	}

	// Retrieve the notification from the store.
	if notification, err = s.store.RetrieveNotification(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("notification not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve notification"))
		return
	}

	// Verify the notification IDs matches the URL parameter.
	if err = checkULIDMatch(notification.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Update the notification read status.
	notification.IsRead = in.IsRead

	if err = s.store.UpdateNotification(ctx, notification); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("notification not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update notification read"))
		return
	}

	// Convert the notification back to the API type.
	if out, err = api.NewNotification(notification); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated notification"))
		return
	}

	if htmx.TriggerUpdateEvent(c, htmx.HTMXNotification) {
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "components/notifications/partials/update.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) DeleteNotificationV1(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	ctx, span, spanEnd := newSpan(c, "api.deleteNotification")
	defer func() { spanEnd("deleted notification", err) }()

	// Parse notification id from URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("notification not found"))
		return
	}

	span.SetAttributes(attrs.ULID(resource.Notification, id))

	// Delete notification from the store.
	if err = s.store.DeleteNotification(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("notification not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete notification"))
		return
	}

	if htmx.TriggerDeleteEvent(c, htmx.HTMXNotification) {
		return
	}

	c.JSON(http.StatusNoContent, api.Reply{Success: true})
}
