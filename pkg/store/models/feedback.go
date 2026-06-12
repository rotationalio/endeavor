package models

import (
	"encoding/json"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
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
	GenerationID   ulid.ULID     `json:"generation_id"` // The ID of the generation this feedback refers to
	UserID         ulid.ULID     `json:"user_id"`       // The ID of the user who provided this feedback
	ExperimentID   ulid.NullULID `json:"experiment_id"` // The ID of the experiment this feedback belongs to (for aggregation reference)
	TestCaseID     ulid.NullULID `json:"test_case_id"`  // The ID of the test case this feedback belongs to (for aggregation reference)
	ReviewID       ulid.NullULID `json:"review_id"`     // The ID of the review associated with this feedback (if any)
	RunID          ulid.NullULID `json:"run_id"`        // The ID of the run associated with this feedback (if any)
	Scores         Scores        `json:"scores"`        // The scores provided by the user for this generation
	user           *User         `json:"-"`             // The user who provided this feedback
	comments       []*Comment    `json:"-"`             // Comments written by the user for the generation
	generationName string        `json:"-"`             // The name of the generation associated with the feedback
}

type FeedbackPage struct {
	Page
	Feedback []*Feedback
}

type EvaluationsSummary struct {
	GenerationID ulid.ULID
	MetricID     ulid.ULID
	Total        int64
	RawAverage   float64
	ScoreCounts  ScoreCounts
}

type ScoreCounts map[string]int64

var _ Model = (*Feedback)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (f *Feedback) Scan(scanner Scanner) error {
	return scanner.Scan(
		&f.ID,
		&f.GenerationID,
		&f.UserID,
		&f.ExperimentID,
		&f.TestCaseID,
		&f.ReviewID,
		&f.RunID,
		&f.Scores,
		&f.Created,
		&f.Modified,
	)
}

func (f *Feedback) ScanExperimentSummary(scanner Scanner) error {
	f.user = &User{}
	return scanner.Scan(
		&f.ID,
		&f.GenerationID,
		&f.UserID,
		&f.ExperimentID,
		&f.TestCaseID,
		&f.Scores,
		&f.Created,
		&f.Modified,
		&f.user.ID,
		&f.user.Name,
		&f.user.Email,
		&f.user.Avatar,
		&f.generationName,
	)
}

func (e *EvaluationsSummary) ScanEvaluationsSummary(scanner Scanner) error {
	return scanner.Scan(
		&e.GenerationID,
		&e.MetricID,
		&e.Total,
		&e.RawAverage,
		&e.ScoreCounts,
	)
}

func (s *ScoreCounts) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), s)
	case []byte:
		return json.Unmarshal(v, s)
	}
	return fmt.Errorf("cannot scan %T into score counts", src)
}

func (f *Feedback) Params() []any {
	return []any{
		f.ID,
		f.GenerationID,
		f.UserID,
		f.ExperimentID,
		f.TestCaseID,
		f.ReviewID,
		f.RunID,
		f.Scores,
		f.Created,
		f.Modified,
	}
}

func (f *Feedback) UpdateParams() []any {
	return []any{
		f.Scores,
		f.Modified,
		f.ID,
	}
}

func (f *Feedback) User() (*User, error) {
	if f.user == nil {
		return nil, errors.ErrMissingAssociation
	}
	return f.user, nil
}

func (f *Feedback) SetUser(user *User) {
	f.user = user
}

func (f *Feedback) Comments() ([]*Comment, error) {
	if f.comments == nil {
		return nil, errors.ErrMissingAssociation
	}
	return f.comments, nil
}

func (f *Feedback) SetComments(comments []*Comment) {
	f.comments = comments
}

func (f *Feedback) GenerationName() string {
	return f.generationName
}
