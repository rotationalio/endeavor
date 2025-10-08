package api

import (
	"html/template"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/markdown"
	"go.rtnl.ai/ulid"
)

type Comment struct {
	ID       ulid.ULID     `json:"id,omitempty"`
	User     *User         `json:"user"`
	Content  template.HTML `json:"content"`
	Created  time.Time     `json:"created"`
	Modified time.Time     `json:"modified"`
}

func NewComment(c *models.Comment) (comment Comment, err error) {
	comment = Comment{
		ID:       c.ID,
		Created:  c.Created,
		Modified: c.Modified,
	}

	var user *models.User
	if user, err = c.User(); err != nil {
		return comment, err
	}
	comment.User = NewUser(user)

	if comment.Content, err = markdown.RenderHTMLWithDefaults(c.Content); err != nil {
		return comment, err
	}

	return comment, nil
}

func NewComments(page *models.CommentPage) (out []Comment, err error) {
	out = make([]Comment, 0, len(page.Comments))
	for _, c := range page.Comments {
		var comment Comment
		if comment, err = NewComment(c); err != nil {
			return nil, err
		}
		out = append(out, comment)
	}

	return out, nil
}

func (c *Comment) Model() *models.Comment {
	return &models.Comment{
		BaseModel: models.BaseModel{ID: c.ID},
		Content:   string(c.Content),
		UserID:    c.User.ID,
	}
}

func (c *Comment) Validate() (err error) {
	if !c.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}
	if c.User != nil && !c.User.IsZero() {
		err = ValidationError(err, ReadOnlyField("user"))
	}
	if c.Content == "" {
		err = ValidationError(err, MissingField("content"))
	}
	if _, err = markdown.RenderHTMLWithDefaults(string(c.Content)); err != nil {
		err = ValidationError(err, IncorrectField("content", "could not parse comment content"))
	}
	if !c.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}
	if !c.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}
	return err
}
