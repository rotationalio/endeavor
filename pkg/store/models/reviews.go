package models

import (
	"fmt"
	"math"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

// Review is a progress report of a user's feedback on a particular experiment. It
// does not capture individual feedback items, but provides a view to the user and
// the experiment of who is required to provide feedback and who has completed it.
type Review struct {
	BaseModel
	ExperimentID ulid.ULID         `json:"experiment_id"` // The ID of the experiment this review belongs to
	UserID       ulid.ULID         `json:"user_id"`       // The ID of the user this review is for
	Status       enum.ReviewStatus `json:"status"`        // The status of the review (e.g. pending, completed)
	NextCase     ulid.ULID         `json:"next_case"`     // The ID of the next test case the user should review
	Completed    int64             `json:"completed"`     // The number of test cases the user has completed
	Total        int64             `json:"total"`         // The total number of test cases in the experiment
	user         *User             `json:"-"`             // The user who is reviewing the experiment
}

type ReviewPage struct {
	Page
	Reviews []*Review
}

// Allows filter of reviews by experiment ID and user ID.
type ReviewCursor struct {
	ULIDCursor
	ExperimentID ulid.ULID
	UserID       ulid.ULID
}

var _ Model = (*Review)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (r *Review) Scan(scanner Scanner) error {
	// TODO: load the number of test cases and completed feedback from the database
	r.user = &User{}
	return scanner.Scan(
		&r.ID,
		&r.ExperimentID,
		&r.UserID,
		&r.Status,
		&r.NextCase,
		&r.Completed,
		&r.Total,
		&r.Created,
		&r.Modified,
		&r.user.ID,
		&r.user.Name,
		&r.user.Email,
		&r.user.Avatar,
		&r.user.Created,
		&r.user.Modified,
	)
}

func (r *Review) Params() []any {
	return []any{
		r.ID,
		r.ExperimentID,
		r.UserID,
		r.Status,
		r.NextCase,
		r.Completed,
		r.Total,
		r.Created,
		r.Modified,
	}
}

func (r *Review) UpdateParams() []any {
	return []any{
		r.UserID,
		r.Status,
		r.NextCase,
		r.Completed,
		r.Total,
		r.Modified,
		r.ID,
	}
}

//===========================================================================
// Helper Methods
//===========================================================================

func (r *Review) Progress() float64 {
	if r.Total == 0 {
		return 0.0
	}
	return float64(r.Completed) / float64(r.Total)
}

func (r *Review) ProgressString() string {
	return fmt.Sprintf("%0.0f%%", math.Round(r.Progress()*100))
}

//===========================================================================
// Associations
//===========================================================================

func (r *Review) User() (*User, error) {
	if r.user == nil {
		return nil, errors.ErrMissingAssociation
	}
	return r.user, nil
}

func (r *Review) SetUser(user *User) {
	r.user = user
}
