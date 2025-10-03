package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/utils"
	"go.rtnl.ai/ulid"
)

// A Run represents the execution of an experiment with respect to test cases.
type Run struct {
	BaseModel
	ExperimentID     ulid.ULID       // The ID of the experiment this run belongs to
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
	taskCount        int64
}

// A RunTask represents a test case that must be executed as part of the run. When a
// run is started, it creates a RunTask for each test case in the experiment, then it
// creates generations for each test case and updates the RunTask with the status and
// generation ID. This model allows us to track the status of the run, to ensure runs
// are completed even when the server fails, and to allow for parallel execution of
// test cases within a run (as a many-to-many map between cases and runs).
type RunTask struct {
	RunID        ulid.ULID       // The ID of the run this task belongs to
	TestCaseID   ulid.ULID       // The ID of the test case this task is for
	GenerationID utils.NullULID  // The ID of the generation produced by this task (if any)
	Status       enum.TaskStatus // Status of the task (e.g. created, running, completed)
	Error        sql.NullString  // Error message if the task failed or was canceled
	Created      time.Time       // Timestamp when the task was created
	Modified     time.Time       // Timestamp when the task was last modified
}

type RunPage struct {
	Page
	Runs []*Run
}

var _ Model = (*Run)(nil)
var _ Model = (*RunTask)(nil)

//===========================================================================
// Database Methods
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
		&r.taskCount,
	)
}

func (r *Run) ScanSummary(scanner Scanner) error {
	return scanner.Scan(
		&r.ID,
		&r.ExperimentID,
		&r.Status,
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

func (r *Run) UpdateParams() []any {
	return []any{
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
		r.Modified,
		r.ID,
	}
}

func (rt *RunTask) Prepare() (bool, error) {
	if rt.Created.IsZero() {
		rt.Created = time.Now().UTC()
		rt.Modified = rt.Created
		rt.Status = enum.TaskStatusCreated
		return true, nil
	}

	rt.Modified = time.Now().UTC()
	return false, nil
}

func (rt *RunTask) Scan(scanner Scanner) error {
	return scanner.Scan(
		&rt.RunID,
		&rt.TestCaseID,
		&rt.GenerationID,
		&rt.Status,
		&rt.Error,
		&rt.Created,
		&rt.Modified,
	)
}

func (rt *RunTask) Params() []any {
	return []any{
		rt.RunID,
		rt.TestCaseID,
		rt.GenerationID,
		rt.Status,
		rt.Error,
		rt.Created,
		rt.Modified,
	}
}

func (rt *RunTask) UpdateParams() []any {
	return []any{
		rt.GenerationID,
		rt.Status,
		rt.Error,
		rt.Modified,
		rt.RunID,
		rt.TestCaseID,
	}
}

//===========================================================================
// Helper Methods
//===========================================================================

func (r *Run) TaskCount() int64 {
	return r.taskCount
}

//===========================================================================
// Associations
//===========================================================================

func (r *Run) Experiment() (*Experiment, error) {
	if r.ExperimentID.IsZero() || r.experiment == nil {
		return nil, errors.ErrMissingAssociation
	}
	return r.experiment, nil
}

func (r *Run) SetExperiment(experiment *Experiment) {
	r.experiment = experiment
}
