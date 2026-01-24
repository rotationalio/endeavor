package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

// Comments are not stored in their individual tables, but rather inline with the
// document they're commenting on (e.g. generations or experiments).
type Comment struct {
	BaseModel
	ObjectID   ulid.ULID        // The ID of the object that the comment is associated with
	ObjectType enum.ContentType // The type of the object that the comment is associated with
	UserID     ulid.ULID        // The ID of the user who made the comment
	Content    string           // The content of the comment (usually in Markdown)
	ReplyTo    ulid.NullULID    // The ID of the comment that this comment is replying to
	user       *User            // The user who made the comment
	replies    []*Comment       // The comments that are replies to this comment
}

type CommentPage struct {
	Page
	Comments []*Comment
}

var _ Model = (*Comment)(nil)

func (c *Comment) User() (*User, error) {
	if c.user == nil {
		return nil, errors.ErrMissingAssociation
	}
	return c.user, nil
}

func (c *Comment) SetReplies(replies []*Comment) {
	c.replies = replies
}

func (c *Comment) Replies() ([]*Comment, error) {
	if c.replies == nil {
		return nil, errors.ErrMissingAssociation
	}
	return c.replies, nil
}

//===========================================================================
// Database Methods
//===========================================================================

// Assumes that user information is loaded with the model via a JOIN.
func (c *Comment) Scan(scanner Scanner) error {
	c.user = &User{}
	return scanner.Scan(
		&c.ID,
		&c.ObjectID,
		&c.ObjectType,
		&c.UserID,
		&c.Content,
		&c.ReplyTo,
		&c.Created,
		&c.Modified,
		&c.user.ID,
		&c.user.Name,
		&c.user.Email,
		&c.user.Avatar,
	)
}

func (c *Comment) Params() []any {
	return []any{
		c.ID,
		c.ObjectID,
		c.ObjectType,
		c.UserID,
		c.Content,
		c.ReplyTo,
		c.Created,
		c.Modified,
	}
}

func (c *Comment) UpdateParams() []any {
	return []any{
		c.Content,
		c.Modified,
		c.ID,
	}
}
