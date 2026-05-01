package api

import (
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

type Notification struct {
	ID          ulid.ULID                  `json:"id"`
	SenderID    ulid.ULID                  `json:"sender_id,omitempty"`
	RecipientID ulid.ULID                  `json:"recipient_id"`
	Type        enum.NotificationType      `json:"type"`
	Title       string                     `json:"title"`
	Message     string                     `json:"message"`
	IsRead      bool                       `json:"is_read"`
	Reference   enum.NotificationReference `json:"reference,omitempty"`
	ReferenceID ulid.ULID                  `json:"reference_id,omitempty"`
	Created     time.Time                  `json:"created"`
	Modified    time.Time                  `json:"modified"`
}

type NotificationList struct {
	Page          *paging.Page        `json:"page"`
	Notifications []*Notification     `json:"notifications"`
	Counts        *NotificationCounts `json:"counts"`
}

type NotificationCounts struct {
	TotalCount  int64 `json:"total_count"`
	UnreadCount int64 `json:"unread_count"`
}

type NotificationListQuery struct {
	paging.PageQuery
	RecipientID string `url:"recipient_id" form:"recipient_id"`
}

type NotificationReadRequest struct {
	IsRead bool `json:"is_read"`
}

func NewNotification(n *models.Notification) (out *Notification, err error) {
	out = &Notification{
		ID:          n.ID,
		RecipientID: n.RecipientID,
		Type:        n.Type,
		Title:       n.Title,
		Message:     n.Message,
		IsRead:      n.IsRead,
		Created:     n.Created,
		Modified:    n.Modified,
	}

	if n.SenderID.Valid {
		out.SenderID = n.SenderID.ULID
	}

	if n.Reference.Valid {
		out.Reference = n.Reference.NotificationReference
	}

	if n.ReferenceID.Valid {
		out.ReferenceID = n.ReferenceID.ULID
	}

	return out, nil
}

func NewNotificationList(page *models.NotificationPage) (out *NotificationList, err error) {
	out = &NotificationList{
		Notifications: make([]*Notification, 0, len(page.Notifications)),
		Counts: &NotificationCounts{
			TotalCount:  page.Counts.TotalCount,
			UnreadCount: page.Counts.UnreadCount,
		},
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Notifications)); err != nil {
		return nil, err
	}

	for _, n := range page.Notifications {
		var notification *Notification
		if notification, err = NewNotification(n); err != nil {
			return nil, err
		}
		out.Notifications = append(out.Notifications, notification)
	}

	return out, nil
}

func (n *Notification) Model() (out *models.Notification, err error) {
	out = &models.Notification{
		BaseModel: models.BaseModel{
			ID:       n.ID,
			Created:  n.Created,
			Modified: n.Modified,
		},
		SenderID:    ulid.NullULID{ULID: n.SenderID, Valid: !n.SenderID.IsZero()},
		RecipientID: n.RecipientID,
		Type:        n.Type,
		Title:       n.Title,
		Message:     n.Message,
		IsRead:      n.IsRead,
		Reference:   enum.NullNotificationReference{NotificationReference: n.Reference, Valid: n.Reference != enum.NotificationReferenceUnknown},
		ReferenceID: ulid.NullULID{ULID: n.ReferenceID, Valid: !n.ReferenceID.IsZero()},
	}

	return out, nil
}

func (n *Notification) Validate(create bool) (err error) {
	if create && !n.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if n.RecipientID.IsZero() {
		err = ValidationError(err, MissingField("recipient_id"))
	}

	if n.Type == enum.NotificationTypeUnknown {
		err = ValidationError(err, MissingField("type"))
	}

	n.Title = strings.TrimSpace(n.Title)
	if n.Title == "" {
		err = ValidationError(err, MissingField("title"))
	}

	n.Message = strings.TrimSpace(n.Message)
	if n.Message == "" {
		err = ValidationError(err, MissingField("message"))
	}

	return err
}
