package models

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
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
	feedback     []*Feedback       // The feedback items associated with this review
	testCases    int64             // Number of test cases in the experiment
	completed    int64             // Number of test cases the user has provided feedback for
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
	return scanner.Scan(
		&r.ID,
		&r.ExperimentID,
		&r.UserID,
		&r.Status,
		&r.NextCase,
		&r.Created,
		&r.Modified,
	)
}

func (r *Review) Params() []any {
	return []any{
		r.ID,
		r.ExperimentID,
		r.UserID,
		r.Status,
		r.NextCase,
		r.Created,
		r.Modified,
	}
}

func (r *Review) UpdateParams() []any {
	return []any{
		r.UserID,
		r.Status,
		r.NextCase,
		r.Modified,
		r.ID,
	}
}

//===========================================================================
// Helper Methods
//===========================================================================

func (r *Review) Progress() float64 {
	if r.testCases == 0 {
		return 0.0
	}
	return float64(r.completed) / float64(r.testCases)
}

func (r *Review) ProgressString() string {
	return fmt.Sprintf("%0.2f%%", r.Progress()*100)
}

func (r *Review) Completed() int64 {
	return r.completed
}

func (r *Review) Total() int64 {
	return r.testCases
}

//===========================================================================
// Associations
//===========================================================================

func (r *Review) Feedback() []*Feedback {
	return r.feedback
}

func (r *Review) SetFeedback(feedback []*Feedback) {
	r.feedback = feedback
}
