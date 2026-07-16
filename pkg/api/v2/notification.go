package api

// Notification API types and conversions for storev2 notifications.

import (
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Notification Types
//=============================================================================

// Notification is the API representation of a storev2 notification.
type Notification struct {
	DTO
	Sender      *User                      `json:"sender,omitempty,omitzero"`
	Recipient   *User                      `json:"recipient,omitempty,omitzero"`
	Type        enum.NotificationType      `json:"type"`
	Title       string                     `json:"title"`
	Message     string                     `json:"message"`
	IsRead      bool                       `json:"is_read"`
	Reference   enum.NotificationReference `json:"reference,omitzero"`
	ReferenceID ulid.ULID                  `json:"reference_id,omitzero"`
}

// NotificationList is the paginated list response for notifications.
type NotificationList struct {
	Page          *paging.Page        `json:"page"`
	Notifications []*Notification     `json:"notifications"`
	Counts        *NotificationCounts `json:"counts"`
}

type NotificationCounts struct {
	TotalCount  int64 `json:"total_count"`
	UnreadCount int64 `json:"unread_count"`
}

// NotificationListQuery binds list query parameters for notifications.
type NotificationListQuery struct {
	paging.PageQuery
}

// MarkNotification is used to mark notifications as read or unread. If the
// mark_read flag is true, the notifications will be marked as read, otherwise they
// will be marked as unread. This is used to mark all notifications or a specific
// notification as read depending on the endpoint.
type MarkNotification struct {
	MarkRead bool `json:"mark_read"`
}

//=============================================================================
// Notification Constructors
//=============================================================================

// NewNotification converts a storev2 notification into an API notification.
func NewNotification(n *models.Notification) *Notification {
	if n == nil {
		return nil
	}

	out := &Notification{
		DTO:         DTO{ID: n.ID, Created: n.Created.Time(), Modified: n.Modified.Time()},
		Sender:      NewUser(n.Sender),
		Recipient:   NewUser(n.Recipient),
		Type:        n.Type,
		Title:       n.Title,
		Message:     n.Message,
		IsRead:      n.IsRead,
		ReferenceID: ulidValue(n.ReferenceID),
	}

	if n.ReferenceType.Valid {
		out.Reference = n.ReferenceType.NotificationReference
	}

	return out
}

// NewNotificationList builds a paginated notification list response.
func NewNotificationList(notifications []*models.Notification, query *paging.PageQuery) *NotificationList {
	out := &NotificationList{
		Page:          paging.NewPage(query),
		Notifications: make([]*Notification, 0, len(notifications)),
		Counts:        &NotificationCounts{},
	}

	for _, n := range notifications {
		if n == nil {
			continue
		}
		out.Notifications = append(out.Notifications, NewNotification(n))
		if !n.IsRead {
			out.Counts.UnreadCount++
		}
		out.Counts.TotalCount++
	}
	return out
}

//=============================================================================
// Notification Methods
//=============================================================================

// IsZero returns true if the notification is zero-valued.
func (n *Notification) IsZero() bool {
	return n == nil || (n.ID.IsZero() && n.Sender == nil && n.Recipient == nil && n.Type == enum.NotificationTypeUnknown && n.Title == "" && n.Message == "" && !n.IsRead && n.Reference == enum.NotificationReferenceUnknown && n.ReferenceID.IsZero())
}
