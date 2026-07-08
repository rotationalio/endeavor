package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// Comments are not stored in their individual tables, but rather inline with the
// document they're commenting on (e.g. generations or experiments).
type Comment struct {
	tidal.BaseModel
	ObjectID   ulid.ULID        // The ID of the object that the comment is associated with
	ObjectType enum.ContentType // The type of the object that the comment is associated with
	UserID     ulid.ULID        // The ID of the user who made the comment
	Content    string           // The content of the comment (usually in Markdown)
	ReplyTo    ulid.NullULID    // The ID of the comment that this comment is replying to

	// Associations
	User    *User      // The user who made the comment
	Replies []*Comment // The comments that are replies to this comment
}

var (
	_ tidal.Model     = (*Comment)(nil)
	_ tidal.Validator = (*Comment)(nil)
)

//===========================================================================
// Model Methods
//===========================================================================

var commentFields = [8]string{
	"id",
	"object_id",
	"object_type",
	"user_id",
	"content",
	"reply_to",
	"created",
	"modified",
}

func (c *Comment) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&c.ID,
		&c.ObjectID,
		&c.ObjectType,
		&c.UserID,
		&c.Content,
		&c.ReplyTo,
		&c.Created,
		&c.Modified,
	)
}

func (c *Comment) Fields(_ tidal.Operation) []string {
	return commentFields[:]
}

func (c *Comment) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "content", Value: c.Content},
			{Name: "modified", Value: c.Modified},
			{Name: "id", Value: c.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: c.ID},
			{Name: "object_id", Value: c.ObjectID},
			{Name: "object_type", Value: c.ObjectType},
			{Name: "user_id", Value: c.UserID},
			{Name: "content", Value: c.Content},
			{Name: "reply_to", Value: c.ReplyTo},
			{Name: "created", Value: c.Created},
			{Name: "modified", Value: c.Modified},
		}
	}
}

// Compare provides a stable total ordering over all persisted Comment fields.
func (c *Comment) Compare(other *Comment) int {
	if c == nil || other == nil {
		if c == other {
			return 0
		}
		if c == nil {
			return -1
		}
		return 1
	}

	if c0 := c.BaseModel.Compare(other.BaseModel); c0 != 0 {
		return c0
	}
	if c0 := c.ObjectID.Compare(other.ObjectID); c0 != 0 {
		return c0
	}
	switch {
	case c.ObjectType < other.ObjectType:
		return -1
	case c.ObjectType > other.ObjectType:
		return 1
	}
	if c0 := c.UserID.Compare(other.UserID); c0 != 0 {
		return c0
	}
	if c0 := strings.Compare(c.Content, other.Content); c0 != 0 {
		return c0
	}
	if c0 := CompareNullULID(c.ReplyTo, other.ReplyTo); c0 != 0 {
		return c0
	}
	if c0 := c.Created.Compare(other.Created); c0 != 0 {
		return c0
	}
	return c.Modified.Compare(other.Modified)
}

// Equal reports whether two Comment values are field-for-field identical,
// excluding in-memory association fields.
func (c *Comment) Equal(other *Comment) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (c *Comment) Resource() resource.Resource {
	return resource.Comment
}
