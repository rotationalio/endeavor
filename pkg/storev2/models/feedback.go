package models

import (
	"go.rtnl.ai/tidal"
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
	tidal.BaseModel
	GenerationID ulid.ULID     `json:"generation_id"` // The ID of the generation this feedback refers to
	UserID       ulid.ULID     `json:"user_id"`       // The ID of the user who provided this feedback
	ExperimentID ulid.NullULID `json:"experiment_id"` // The ID of the experiment this feedback belongs to (for aggregation reference)
	TestCaseID   ulid.NullULID `json:"test_case_id"`  // The ID of the test case this feedback belongs to (for aggregation reference)
	ReviewID     ulid.NullULID `json:"review_id"`     // The ID of the review associated with this feedback (if any)
	Scores       Scores        `json:"scores"`        // The scores provided by the user for this generation
}

// Scores is a mapping of metric ID to the score value provided by the user.
type Scores map[ulid.ULID]float64

// ScoreSummary is a mapping of metric ID to a [stats.Statistics].
type ScoreSummary map[ulid.ULID]*stats.Statistics[float64]
