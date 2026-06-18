package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

type Notification struct {
	tidal.BaseModel
	SenderID      ulid.NullULID                  // The ID of the sender of the notification
	RecipientID   ulid.ULID                      // The ID of the recipient of the notification
	Type          enum.NotificationType          // The type of notification (ex. review request)
	Title         string                         // The title of the notification
	Message       string                         // The notification message
	IsRead        bool                           // Whether the notification has been read by the recipient
	ReferenceType enum.NullNotificationReference // The reference object type the notification is associated with (ex. agent, experiment)
	ReferenceID   ulid.NullULID                  // The reference object id
}

type NotificationCounts struct {
	TotalCount  int64
	UnreadCount int64
}

var (
	_ tidal.Model     = (*Notification)(nil)
	_ tidal.Validator = (*Notification)(nil)
)

//===========================================================================
// Database Methods
//===========================================================================

var notificationFields = [11]string{
	"id",
	"sender_id",
	"recipient_id",
	"type",
	"title",
	"message",
	"is_read",
	"reference_type",
	"reference_id",
	"created",
	"modified",
}

func (n *Notification) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&n.ID,
		&n.SenderID,
		&n.RecipientID,
		&n.Type,
		&n.Title,
		&n.Message,
		&n.IsRead,
		&n.ReferenceType,
		&n.ReferenceID,
		&n.Created,
		&n.Modified,
	)
}

func (n *Notification) Fields(_ tidal.Operation) []string {
	return notificationFields[:]
}

func (n *Notification) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "sender_id", Value: n.SenderID},
			{Name: "recipient_id", Value: n.RecipientID},
			{Name: "type", Value: n.Type},
			{Name: "title", Value: n.Title},
			{Name: "message", Value: n.Message},
			{Name: "is_read", Value: n.IsRead},
			{Name: "reference_type", Value: n.ReferenceType},
			{Name: "reference_id", Value: n.ReferenceID},
			{Name: "modified", Value: n.Modified},
			{Name: "id", Value: n.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: n.ID},
			{Name: "sender_id", Value: n.SenderID},
			{Name: "recipient_id", Value: n.RecipientID},
			{Name: "type", Value: n.Type},
			{Name: "title", Value: n.Title},
			{Name: "message", Value: n.Message},
			{Name: "is_read", Value: n.IsRead},
			{Name: "reference_type", Value: n.ReferenceType},
			{Name: "reference_id", Value: n.ReferenceID},
			{Name: "created", Value: n.Created},
			{Name: "modified", Value: n.Modified},
		}
	}
}

func (n *Notification) Validate(_ tidal.Operation) (err error) {
	if n.Type == enum.NotificationTypeUnknown {
		err = errors.Join(err, errors.ErrMissingNotificationType)
	}

	return err
}
