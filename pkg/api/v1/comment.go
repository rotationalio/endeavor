package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Comment struct {
	ID       ulid.ULID `json:"id,omitempty"`
	Content  string    `json:"content"`
	UserID   ulid.ULID `json:"user_id"`
	Author   string    `json:"author"`
	Avatar   string    `json:"avatar"`
	Created  time.Time `json:"created,omitempty"`
	Modified time.Time `json:"modified,omitempty"`
}

func NewComment(c *models.Comment) Comment {
	return Comment{
		ID:       c.ID,
		Content:  c.Content,
		UserID:   c.UserID,
		Author:   c.Author,
		Avatar:   c.Avatar,
		Created:  c.Created,
		Modified: c.Modified,
	}
}

func (c *Comment) Model() *models.Comment {
	return &models.Comment{
		BaseModel: models.BaseModel{ID: c.ID},
		Content:   c.Content,
		UserID:    c.UserID,
		Author:    c.Author,
		Avatar:    c.Avatar,
	}
}

func (c *Comment) Validate() (err error) {
	if !c.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}
	if c.Content == "" {
		err = ValidationError(err, MissingField("content"))
	}
	if c.UserID.IsZero() {
		err = ValidationError(err, MissingField("user_id"))
	}
	if c.Author == "" {
		err = ValidationError(err, MissingField("author"))
	}
	if c.Avatar == "" {
		err = ValidationError(err, MissingField("avatar"))
	}
	if !c.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}
	if !c.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}
	return err
}
