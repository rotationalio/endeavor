package api

import (
	"net/http"
	"strings"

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
	Content    string           `json:"content"`            // The comment content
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
		DTO:     DTO{ID: c.ID, Created: c.Created.Time(), Modified: c.Modified.Time()},
		Content: c.Content,
		User:    NewUser(c.User),
		Replies: make([]*Comment, 0, len(c.Replies)),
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
		BaseModel:  tidal.BaseModel{ID: c.ID, Created: fields.Time(c.Created), Modified: fields.Time(c.Modified)},
		ObjectID:   c.ObjectID,
		ObjectType: c.ObjectType,
		UserID:     c.User.DTO.ID,
		Content:    c.Content,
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

		if uerr := c.User.Validate(method); uerr != nil {
			var verrs errors.ValidationErrors
			if errors.As(uerr, &verrs) {
				err = errors.ValidationError(err, verrs.Prefix("user")...)
			} else {
				err = errors.ValidationError(err, errors.IncorrectField("user", uerr.Error()))
			}
		}
	}

	if len(c.Replies) > 0 {
		err = errors.ValidationError(err, errors.ReadOnlyField("replies"))
	}

	return err
}
