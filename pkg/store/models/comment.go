package models

import (
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

// Comments are not stored in their individual tables, but rather inline with the
// document they're commenting on (e.g. generations or experiments).
type Comment struct {
	BaseModel
	Content    string    // The content of the comment (usually in Markdown)
	ObjectID   ulid.ULID // The ID of the object that the comment is associated with
	ObjectType string    // The type of the object that the comment is associated with
	UserID     ulid.ULID // The ID of the user who made the comment
	user       *User     // The user who made the comment
}

type CommentPage struct {
	Page
	Comments []*Comment
}

var _ Model = (*Comment)(nil)

func (c *Comment) SetUser(user *User) {
	c.user = user
}

func (c *Comment) User() (*User, error) {
	if c.user == nil {
		return nil, errors.ErrMissingAssociation
	}

	return c.user, nil
}

//===========================================================================
// Database Methods
//===========================================================================

func (c *Comment) Scan(scanner Scanner) error {
	return scanner.Scan(
		&c.ID,
		&c.UserID,
		&c.Content,
		&c.Created,
		&c.Modified,
	)
}

func (c *Comment) Params() []any {
	return []any{
		c.ID,
		c.UserID,
		c.Content,
		c.Created,
		c.Modified,
	}
}

func (c *Comment) UpdateParams() []any {
	return []any{
		c.UserID,
		c.Content,
		c.Modified,
		c.ID,
	}
}
