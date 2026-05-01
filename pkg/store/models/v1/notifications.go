package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

type Notification struct {
	BaseModel
	SenderID    ulid.NullULID                  // The ID of the sender of the notification
	RecipientID ulid.ULID                      // The ID of the recipient of the notification
	Type        enum.NotificationType          // The type of notification (ex. review request)
	Title       string                         // The title of the notification
	Message     string                         // The notification message
	IsRead      bool                           // Whether the notification has been read by the recipient
	Reference   enum.NullNotificationReference // The reference object type the notification is associated with (ex. agent, experiment)
	ReferenceID ulid.NullULID                  // The reference object id
}

type NotificationPage struct {
	Page
	Notifications []*Notification
	Counts        NotificationCounts
}

type NotificationCounts struct {
	TotalCount  int64
	UnreadCount int64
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
		&n.Type,
		&n.Title,
		&n.Message,
		&n.IsRead,
		&n.Reference,
		&n.ReferenceID,
		&n.Created,
		&n.Modified,
	)
}

func (n *Notification) ScanCounts(scanner Scanner) (totalCount, unreadCount int64, err error) {
	err = scanner.Scan(
		&n.ID,
		&n.SenderID,
		&n.RecipientID,
		&n.Type,
		&n.Title,
		&n.Message,
		&n.IsRead,
		&n.Reference,
		&n.ReferenceID,
		&n.Created,
		&n.Modified,
		&totalCount,
		&unreadCount,
	)

	return totalCount, unreadCount, err
}

func (n *Notification) Params() []any {
	return []any{
		n.ID,
		n.SenderID,
		n.RecipientID,
		n.Type,
		n.Title,
		n.Message,
		n.IsRead,
		n.Reference,
		n.ReferenceID,
		n.Created,
		n.Modified,
	}
}

func (n *Notification) UpdateParams() []any {
	return []any{
		n.SenderID,
		n.RecipientID,
		n.Type,
		n.Title,
		n.Message,
		n.IsRead,
		n.Reference,
		n.ReferenceID,
		n.Modified,
		n.ID,
	}
}
