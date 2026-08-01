package api

import (
	"fmt"
	"html/template"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Review is the API representation of an experiment reviewer assignment.
type Review struct {
	DTO
	ExperimentID ulid.ULID         `json:"experiment_id"`
	UserID       ulid.ULID         `json:"user_id"`
	Status       enum.ReviewStatus `json:"status"`
	User         *User             `json:"user,omitempty"`
	Completed    int64             `json:"completed"`
	Total        int64             `json:"total"`
	Percent      float64           `json:"percent"`
	Progress     string            `json:"progress"`
}

type ReviewList struct {
	Page    *paging.Page `json:"page"`
	Reviews []*Review    `json:"reviews"`
}

type ReviewListQuery struct {
	paging.PageQuery
	ExperimentID ulid.ULID `form:"experiment_id"`
}

type InviteReviewers struct {
	ExperimentID ulid.ULID   `json:"experiment_id"`
	Reviewers    []ulid.ULID `json:"reviewers"`
}

func NewReview(review *models.Review, user *models.User, completed, total int64) *Review {
	if review == nil {
		return nil
	}

	percent := 0.0
	if total > 0 {
		percent = float64(completed) / float64(total) * 100
	}

	return &Review{
		DTO:          DTO{ID: review.ID, Created: review.Created.Time(), Modified: review.Modified.Time()},
		ExperimentID: review.ExperimentID,
		UserID:       review.UserID,
		Status:       review.Status,
		User:         NewUser(user),
		Completed:    completed,
		Total:        total,
		Percent:      percent,
		Progress:     fmt.Sprintf("%d/%d", completed, total),
	}
}

func NewReviewList(reviews []*Review, query *ReviewListQuery) *ReviewList {
	out := &ReviewList{
		Page:    paging.NewPage(&query.PageQuery),
		Reviews: make([]*Review, 0, len(reviews)),
	}
	out.Reviews = append(out.Reviews, reviews...)
	return out
}

func (r *Review) ProgressStyleTag() template.HTMLAttr {
	if r == nil {
		return ""
	}
	return template.HTMLAttr(fmt.Sprintf(`style="width: %.1f%%;"`, r.Percent))
}

func (r *Review) Validate(method string) (err error) {
	if r == nil {
		return errors.MissingField("review")
	}
	err = r.DTO.Validate(method)
	if r.ExperimentID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("experiment_id"))
	}
	if r.UserID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("user_id"))
	}
	return err
}

func (in *InviteReviewers) Validate() (err error) {
	if in == nil || in.ExperimentID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("experiment_id"))
	}
	if in == nil || len(in.Reviewers) == 0 {
		err = errors.ValidationError(err, errors.MissingField("reviewers"))
	}
	for _, reviewerID := range in.Reviewers {
		if reviewerID.IsZero() {
			err = errors.ValidationError(err, errors.IncorrectField("reviewers", "contains an invalid user ID"))
			break
		}
	}
	return err
}
