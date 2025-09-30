package models

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

// A Run represents the execution of an experiment with respect to test cases.
type Run struct {
	BaseModel
	ExperimentID     ulid.ULID       // The ID of the experiment this run belongs to
	TestCaseIDs      []ulid.ULID     // List of test case IDs associated with this run
	GenerationIDs    []ulid.ULID     // Results of each test case in the run
	Status           enum.TaskStatus // Status of the run (e.g. created, running, completed)
	InputTokens      int64           // Number of input tokens used in the run
	OutputTokens     int64           // Number of output tokens generated in the run
	TotalCost        float64         // Total cost of the run in USD
	EnergyCost       float64         // Total energy cost of the run in kWh
	InferenceLatency time.Duration   // Latency of the inference process
	Completed        int64           // Total number of successful generations in the run
	Failed           int64           // Total number of failed generations in the run
	Canceled         int64           // The total number of canceled generations in the run
	Scores           Scores          // Aggregated computed metrics for the run (by metric) including NLP tasks
	experiment       *Experiment
	testCases        []*TestCase
	generationsCount *int64
}

type RunPage struct {
	Page
	Runs []*Run
}

var _ Model = (*Run)(nil)

//===========================================================================
// Scanning and Params
//===========================================================================

func (r *Run) Scan(scanner Scanner) error {
	return scanner.Scan(
		&r.ID,
		&r.ExperimentID,
		&r.Status,
		&r.InputTokens,
		&r.OutputTokens,
		&r.TotalCost,
		&r.EnergyCost,
		&r.InferenceLatency,
		&r.Completed,
		&r.Failed,
		&r.Canceled,
		&r.Scores,
		&r.Created,
		&r.Modified,
	)
}

func (r *Run) Params() []any {
	return []any{
		r.ID,
		r.ExperimentID,
		r.Status,
		r.InputTokens,
		r.OutputTokens,
		r.TotalCost,
		r.EnergyCost,
		r.InferenceLatency,
		r.Completed,
		r.Failed,
		r.Canceled,
		r.Scores,
		r.Created,
		r.Modified,
	}
}

//===========================================================================
// Helper Methods
//===========================================================================

func (r *Run) CountGenerations() int64 {
	// TODO: execute this from the database
	if r.generationsCount != nil {
		return *r.generationsCount
	}
	count := int64(len(r.GenerationIDs))
	r.generationsCount = &count
	return count
}

//===========================================================================
// Associations
//===========================================================================

func (r *Run) SetExperiment(exp *Experiment) {
	r.experiment = exp
	if exp != nil {
		r.ExperimentID = exp.ID
	}
}

func (r *Run) GetExperiment() (*Experiment, error) {
	if r.ExperimentID.IsZero() {
		return nil, errors.ErrMissingAssociation
	}
	return r.experiment, nil
}

func (r *Run) SetTestCases(testCases []*TestCase) {
	r.testCases = testCases
	if len(testCases) > 0 {
		r.TestCaseIDs = make([]ulid.ULID, len(testCases))
		for i, tc := range testCases {
			r.TestCaseIDs[i] = tc.ID
		}
	}
}

func (r *Run) GetTestCases() ([]*TestCase, error) {
	if len(r.testCases) == 0 {
		return nil, errors.ErrMissingAssociation
	}
	return r.testCases, nil
}
