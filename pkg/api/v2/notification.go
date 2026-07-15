package api

// Notification API types and conversions for storev2 notifications.

import (
	"net/http"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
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
	RecipientID string `url:"recipient_id" form:"recipient_id"`
}

type NotificationReadRequest struct {
	IsRead bool `json:"is_read"`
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
// Notification Conversions
//=============================================================================

// Normalize trims user-controlled string fields before validation or conversion.
func (n *Notification) Normalize() {
	if n == nil {
		return
	}

	n.Title = strings.TrimSpace(n.Title)
	n.Message = strings.TrimSpace(n.Message)
}

// Model converts the API notification into a store notification.
func (n *Notification) Model() (*models.Notification, error) {
	if n == nil {
		return nil, nil
	}

	n.Normalize()

	out := &models.Notification{
		BaseModel:     tidal.BaseModel{ID: n.ID, Created: fields.Time(n.Created), Modified: fields.Time(n.Modified)},
		Type:          n.Type,
		Title:         n.Title,
		Message:       n.Message,
		IsRead:        n.IsRead,
		ReferenceType: enum.NullNotificationReference{NotificationReference: n.Reference, Valid: n.Reference != enum.NotificationReferenceUnknown},
		ReferenceID:   nullULID(n.ReferenceID),
	}

	if n.Sender != nil {
		out.SenderID = nullULID(n.Sender.DTO.ID)
	}

	if n.Recipient != nil {
		out.RecipientID = n.Recipient.DTO.ID
	}

	return out, nil
}

//=============================================================================
// Notification Validation
//=============================================================================

// Validate checks notification payload constraints for create or update requests.
func (n *Notification) Validate(method string) (err error) {
	n.Normalize()
	err = n.DTO.Validate(method)

	if n.Type == enum.NotificationTypeUnknown {
		err = errors.ValidationError(err, errors.MissingField("type"))
	}
	if n.Title == "" {
		err = errors.ValidationError(err, errors.MissingField("title"))
	}
	if n.Message == "" {
		err = errors.ValidationError(err, errors.MissingField("message"))
	}
	if n.Reference == enum.NotificationReferenceUnknown {
		err = errors.ValidationError(err, errors.MissingField("reference"))
	}
	if method == http.MethodPost && n.ReferenceID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("reference_id"))
	}

	if n.Sender != nil {
		if method == http.MethodPost && n.Sender.DTO.ID.IsZero() {
			err = errors.ValidationError(err, errors.MissingField("sender.id"))
		}
	}

	if method == http.MethodPost && n.Recipient == nil {
		err = errors.ValidationError(err, errors.MissingField("recipient"))
	}

	if n.Recipient != nil {
		if method == http.MethodPost && n.Recipient.DTO.ID.IsZero() {
			err = errors.ValidationError(err, errors.MissingField("recipient.id"))
		}
	}

	return err
}

//=============================================================================
// Notification Methods
//=============================================================================

// IsZero returns true if the notification is zero-valued.
func (n *Notification) IsZero() bool {
	return n == nil || (n.ID.IsZero() && n.Sender == nil && n.Recipient == nil && n.Type == enum.NotificationTypeUnknown && n.Title == "" && n.Message == "" && !n.IsRead && n.Reference == enum.NotificationReferenceUnknown && n.ReferenceID.IsZero())
}
