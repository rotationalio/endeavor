package api

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/gomarkdown/markdown"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

type Comment struct {
	DTO
	ObjectURL       string        `json:"object_url,omitempty"`                // URL reference to the object being commented on (readonly)
	RenderedContent template.HTML `json:"rendered_content,omitempty,omitzero"` // The comment content rendered as HTML (readonly)
	Content         string        `json:"content,omitempty,omitzero"`          // The comment content as provided by the user
	ReplyTo         ulid.ULID     `json:"reply_to,omitempty"`                  // The ID of the comment this comment is replying to

	// Associations
	User    *User      `json:"user"`              // The user who made the comment
	Replies []*Comment `json:"replies,omitempty"` // The comments that are replies to this comment
}

type CommentList struct {
	Page     *paging.Page `json:"page"`
	Comments []*Comment   `json:"comments"`
}

type CommentListQuery struct {
	paging.PageQuery
	ObjectID   ulid.ULID        `url:"object_id" form:"object_id"`
	ObjectType enum.ContentType `url:"object" form:"object"`
}

//=============================================================================
// Comment Constructors
//=============================================================================

func NewComment(c *models.Comment) *Comment {
	if c == nil {
		return nil
	}

	out := &Comment{
		DTO:     DTO{ID: c.ID, Created: c.Created.Time(), Modified: c.Modified.Time()},
		Content: c.Content,
		User:    NewUser(c.User),
		Replies: make([]*Comment, 0, len(c.Replies)),
	}

	// Render the content by converting markdown to HTML and casting to the template.HTML type
	// using the default parser and renderer.
	out.RenderedContent = template.HTML(markdown.ToHTML([]byte(c.Content), nil, nil))

	// Set the object URL based on the object type and ID.
	out.ObjectURL = fmt.Sprintf("/v2/%s/%s/comments/%s", c.ObjectType.Pluralize(), c.ObjectID, c.ID)

	// Set the reply to ID if it is valid.
	if c.ReplyTo.Valid {
		out.ReplyTo = c.ReplyTo.ULID
	}

	for _, reply := range c.Replies {
		out.Replies = append(out.Replies, NewComment(reply))
	}

	return out
}

func NewCommentList(comments []*models.Comment, query *paging.PageQuery) *CommentList {
	out := &CommentList{
		Page:     paging.NewPage(query),
		Comments: make([]*Comment, 0, len(comments)),
	}

	for _, comment := range comments {
		if comment == nil {
			continue
		}
		out.Comments = append(out.Comments, NewComment(comment))
	}

	return out
}

//=============================================================================
// Comment Conversions
//=============================================================================

func (c *Comment) Normalize() {
	if c == nil {
		return
	}

	c.Content = strings.TrimSpace(c.Content)
}

func (c *Comment) Model() (*models.Comment, error) {
	if c == nil {
		return nil, nil
	}

	c.Normalize()

	out := &models.Comment{
		BaseModel: tidal.BaseModel{ID: c.ID, Created: fields.Time(c.Created), Modified: fields.Time(c.Modified)},
		Content:   c.Content,
		ReplyTo:   nullULID(c.ReplyTo),
	}

	return out, nil
}

//=============================================================================
// Comment Validation
//=============================================================================

func (c *Comment) Validate(method string) (err error) {
	c.Normalize()
	err = c.DTO.Validate(method)

	if c.ObjectURL != "" {
		err = errors.ValidationError(err, errors.ReadOnlyField("object_url"))
	}

	if c.RenderedContent != "" {
		err = errors.ValidationError(err, errors.ReadOnlyField("rendered_content"))
	}

	if c.Content == "" {
		err = errors.ValidationError(err, errors.MissingField("content"))
	}

	if !c.ReplyTo.IsZero() && method != http.MethodPost {
		err = errors.ValidationError(err, errors.ReadOnlyField("reply_to"))
	}

	if c.User != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("user"))
	}

	if len(c.Replies) > 0 {
		err = errors.ValidationError(err, errors.ReadOnlyField("replies"))
	}

	return err
}
