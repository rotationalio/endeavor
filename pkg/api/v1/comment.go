package api

import (
	"fmt"
	"html/template"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/web/markdown"
	"go.rtnl.ai/ulid"
)

type Comment struct {
	ID       ulid.ULID     `json:"id,omitempty"`
	URL      string        `json:"url,omitempty"`
	User     *User         `json:"user"`
	Content  template.HTML `json:"content"`
	Created  time.Time     `json:"created"`
	Modified time.Time     `json:"modified"`
	Replies  []*Comment    `json:"replies,omitempty"`
}

type CommentList struct {
	Page     *paging.Page `json:"page,omitempty"`
	Comments []*Comment   `json:"comments"`
}

func NewComment(c *models.Comment) (comment *Comment, err error) {
	comment = &Comment{
		ID:       c.ID,
		Created:  c.Created,
		Modified: c.Modified,
	}

	// The relative URL is computed using the object type and ID.
	// This does not use the routes, but is a best guess at the comment detail URL.
	comment.URL = fmt.Sprintf("/v1/%s/%s/comments/%s", c.ObjectType.Pluralize(), c.ObjectID, c.ID)

	var user *models.User
	if user, err = c.User(); err != nil {
		return comment, err
	}
	comment.User = NewUser(user)

	if comment.Content, err = markdown.RenderHTMLWithDefaults(c.Content); err != nil {
		return comment, err
	}

	if replies, err := c.Replies(); err == nil {
		comment.Replies = make([]*Comment, 0, len(replies))
		for _, r := range replies {
			var reply *Comment
			if reply, err = NewComment(r); err == nil {
				comment.Replies = append(comment.Replies, reply)
			}
		}
	}

	return comment, nil
}

func NewCommentList(page *models.CommentPage) (out *CommentList, err error) {

	out = &CommentList{
		Comments: make([]*Comment, 0, len(page.Comments)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Comments)); err != nil {
		return nil, err
	}

	for _, c := range page.Comments {
		var comment *Comment
		if comment, err = NewComment(c); err != nil {
			return nil, err
		}
		out.Comments = append(out.Comments, comment)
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
	if _, verr := markdown.RenderHTMLWithDefaults(string(c.Content)); verr != nil {
		err = ValidationError(err, IncorrectField("content", "invalid markdown content"))
	}
	if len(c.Replies) != 0 {
		err = ValidationError(err, ReadOnlyField("replies"))
	}
	if !c.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}
	if !c.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}
	return err
}
