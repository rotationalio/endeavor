package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

type Notification struct {
	BaseModel
	SenderID    ulid.ULID                // The ID of the sender of the notification
	RecipientID ulid.ULID                // The ID of the recipient of the notification
	Title       string                   // The title of the notification
	Message     string                   // The notification message
	Subject     enum.NotificationSubject // The subject the notification is associated with (ex. agent, experiment)
	SubjectID   ulid.ULID                // The subject id
	Type        enum.NotificationType    // The type of notification (ex. review request)
	IsRead      bool                     // Whether the notification has been read by the recipient
}

type NotificationPage struct {
	Page
	Notifications []*Notification
}

var _ Model = (*Notification)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (n *Notification) Scan(scanner Scanner) error {
	return scanner.Scan(
		&n.ID,
		&n.SenderID,
		&n.RecipientID,
		&n.Title,
		&n.Message,
		&n.Subject,
		&n.SubjectID,
		&n.Type,
		&n.IsRead,
		&n.Created,
		&n.Modified,
	)
}

func (n *Notification) Params() []any {
	return []any{
		n.ID,
		n.SenderID,
		n.RecipientID,
		n.Title,
		n.Message,
		n.Subject,
		n.SubjectID,
		n.Type,
		n.IsRead,
		n.Created,
		n.Modified,
	}
}

func (n *Notification) UpdateParams() []any {
	return []any{
		n.SenderID,
		n.RecipientID,
		n.Title,
		n.Message,
		n.Subject,
		n.SubjectID,
		n.Type,
		n.IsRead,
		n.Modified,
		n.ID,
	}
}
