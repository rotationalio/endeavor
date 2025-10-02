package models

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/stats"
)

// Feedback collects all of the user supplied values for all metrics for a single
// generation. This allows us to easily capture the feedback from a single user in a
// single place and allow aggregations over multiple users for an experiment.
// The unique key for feedback is a combination of generation_id and user_id.
//
// NOTE: to look up the review associated with the feedback, use the experiment_id,
// user_id composite key. We're not going to store the review_id directly since these
// data objects are managed independently.
type Feedback struct {
	BaseModel
	GenerationID ulid.ULID `json:"generation_id"` // The ID of the generation this feedback refers to
	UserID       ulid.ULID `json:"user_id"`       // The ID of the user who provided this feedback
	ExperimentID ulid.ULID `json:"experiment_id"` // The ID of the experiment this feedback belongs to (for aggregation reference)
	TestCaseID   ulid.ULID `json:"test_case_id"`  // The ID of the test case this feedback belongs to (for aggregation reference)
	Scores       Scores    `json:"scores"`        // The scores provided by the user for this generation
}

// Scores is a mapping of metric ID to the score value provided by the user.
type Scores map[ulid.ULID]float64

// StatsScores is a mapping of metric ID to a [stats.Statistics].
type StatsScores[T stats.Number] map[ulid.ULID]stats.Statistics[T]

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

func (r *Review) Feedback() []*Feedback {
	return r.feedback
}

func (r *Review) SetFeedback(feedback []*Feedback) {
	r.feedback = feedback
}
