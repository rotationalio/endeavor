package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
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
	_ tidal.Preparer  = (*Comment)(nil)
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

func (c *Comment) Scan(op tidal.Operation, scanner tidal.Scanner) error {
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

func (c *Comment) Fields(op tidal.Operation) []string {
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

func (c *Comment) Prepare(op tidal.Operation) {
	c.BaseModel.Prepare(op)
}

func (c *Comment) Validate(op tidal.Operation) (err error) {
	if c.User == nil {
		return errors.Join(err, errors.ErrMissingAssociation)
	}

	if c.Replies == nil {
		return errors.Join(err, errors.ErrMissingAssociation)
	}

	return err
}
