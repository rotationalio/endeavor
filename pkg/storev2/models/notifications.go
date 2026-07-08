package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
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

	// Associations
	Sender    *User
	Recipient *User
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
			{Name: "is_read", Value: n.IsRead},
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

// Compare provides a stable total ordering over all persisted Notification fields.
func (n *Notification) Compare(other *Notification) int {
	if n == nil || other == nil {
		if n == other {
			return 0
		}
		if n == nil {
			return -1
		}
		return 1
	}

	if c := n.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := CompareNullULID(n.SenderID, other.SenderID); c != 0 {
		return c
	}
	if c := n.RecipientID.Compare(other.RecipientID); c != 0 {
		return c
	}
	switch {
	case n.Type < other.Type:
		return -1
	case n.Type > other.Type:
		return 1
	}
	if c := strings.Compare(n.Title, other.Title); c != 0 {
		return c
	}
	if c := strings.Compare(n.Message, other.Message); c != 0 {
		return c
	}
	switch {
	case n.IsRead && !other.IsRead:
		return 1
	case !n.IsRead && other.IsRead:
		return -1
	}
	if n.ReferenceType.Valid != other.ReferenceType.Valid {
		if n.ReferenceType.Valid {
			return 1
		}
		return -1
	}
	if n.ReferenceType.Valid {
		switch {
		case n.ReferenceType.NotificationReference < other.ReferenceType.NotificationReference:
			return -1
		case n.ReferenceType.NotificationReference > other.ReferenceType.NotificationReference:
			return 1
		}
	}
	if c := CompareNullULID(n.ReferenceID, other.ReferenceID); c != 0 {
		return c
	}
	if c := n.Created.Compare(other.Created); c != 0 {
		return c
	}
	return n.Modified.Compare(other.Modified)
}

// Equal reports whether two Notification values are field-for-field identical.
func (n *Notification) Equal(other *Notification) bool {
	if n == nil || other == nil {
		return n == other
	}
	return n.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (n *Notification) Resource() resource.Resource {
	return resource.Notification
}
