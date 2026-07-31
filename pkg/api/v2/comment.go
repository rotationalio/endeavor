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
	ObjectID   ulid.ULID        `json:"object_id"`          // The ID of the object the comment is associated with
	ObjectType enum.ContentType `json:"object"`             // The type of object the comment is associated with
	Content    template.HTML    `json:"content"`            // The comment content
	ReplyTo    ulid.ULID        `json:"reply_to,omitempty"` // The ID of the comment this comment is replying to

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
	ExperimentID string `url:"experiment_id" form:"experiment_id"`
	GenerationID string `url:"generation_id" form:"generation_id"`
}

//=============================================================================
// Comment Constructors
//=============================================================================

func NewComment(c *models.Comment) *Comment {
	if c == nil {
		return nil
	}

	out := &Comment{
		DTO:        DTO{ID: c.ID, Created: c.Created.Time(), Modified: c.Modified.Time()},
		ObjectID:   c.ObjectID,
		ObjectType: c.ObjectType,
		Content:    template.HTML(markdown.ToHTML([]byte(c.Content), nil, nil)),
		User:       NewUser(c.User),
		Replies:    make([]*Comment, 0, len(c.Replies)),
	}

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

func (c *Comment) URL() string {
	return fmt.Sprintf("/v2/%s/%s/comments/%s", c.ObjectType.Pluralize(), c.ObjectID, c.ID)
}

//=============================================================================
// Comment Conversions
//=============================================================================

func (c *Comment) Normalize() {
	if c == nil {
		return
	}

	c.Content = template.HTML(strings.TrimSpace(string(c.Content)))
}

func (c *Comment) Model() (*models.Comment, error) {
	if c == nil {
		return nil, nil
	}

	c.Normalize()

	out := &models.Comment{
		BaseModel:  tidal.BaseModel{ID: c.ID, Created: fields.Time(c.Created), Modified: fields.Time(c.Modified)},
		ObjectID:   c.ObjectID,
		ObjectType: c.ObjectType,
		UserID:     c.User.DTO.ID,
		Content:    string(c.Content),
		ReplyTo:    nullULID(c.ReplyTo),
	}

	return out, nil
}

//=============================================================================
// Comment Validation
//=============================================================================

func (c *Comment) Validate(method string) (err error) {
	c.Normalize()
	err = c.DTO.Validate(method)

	if c.ObjectID.IsZero() && method == http.MethodPost {
		err = errors.ValidationError(err, errors.MissingField("object_id"))
	}

	if c.ObjectType == enum.ContentTypeUnknown && method == http.MethodPost {
		err = errors.ValidationError(err, errors.MissingField("object"))
	}

	if !c.ObjectID.IsZero() && method == http.MethodPut {
		err = errors.ValidationError(err, errors.ReadOnlyField("object_id"))
	}

	if c.ObjectType != enum.ContentTypeUnknown && method == http.MethodPut {
		err = errors.ValidationError(err, errors.ReadOnlyField("object"))
	}

	if c.Content == "" {
		err = errors.ValidationError(err, errors.MissingField("content"))
	}

	if !c.ReplyTo.IsZero() && method != http.MethodPost {
		err = errors.ValidationError(err, errors.ReadOnlyField("reply_to"))
	}

	if c.User == nil && method == http.MethodPost {
		err = errors.ValidationError(err, errors.MissingField("user"))
	}

	if c.User != nil {
		// User only allowed on create
		if method != http.MethodPost {
			err = errors.ValidationError(err, errors.ReadOnlyField("user"))
		}

		// User ID is required
		if c.User.DTO.ID.IsZero() {
			err = errors.ValidationError(err, errors.MissingField("user.id"))
		}
	}

	if len(c.Replies) > 0 {
		err = errors.ValidationError(err, errors.ReadOnlyField("replies"))
	}

	return err
}
