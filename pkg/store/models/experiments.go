package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

// An Experiment is a fixed configuration of prompt templates, model, and parameters
// in order to evaluate the performance of a task. In general, an experiment's
// configuration should not be modified in order to maintain the integrity of the
// results. Instead, a new experiment is created with a different configuration.
// Experiments can be promoted to a production state after feedback is provided.
type Experiment struct {
	BaseModel
	Name          string                // Name of the experiment
	Slug          string                // Slug for reference in URLs
	Status        enum.ExperimentStatus // Status of the experiment (e.g. draft, ready, active, archived)
	TaskID        ulid.ULID             // The ID of the task this experiment belongs to
	LLMID         ulid.ULID             // The ID of the model used in this experiment
	Prompts       Prompts               // Prompts used for the experiment
	ModelParams   ModelParameters       // Parameters passed to the model
	TestCaseIDs   []ulid.ULID           // List of test case IDs associated with this experiment
	RunIDs        []ulid.ULID           // List of run IDs associated with this experiment
	GenerationIDs []ulid.ULID           // List of generation IDs associated with this experiment

	task        *Task         // The task this experiment belongs to
	llm         *LLM          // The model used in this experiment
	testCases   []*TestCase   // List of test cases associated with this experiment
	runs        []*Run        // List of runs associated with this experiment
	generations []*Generation // List of generations associated with this experiment
	reviews     []*Review     // List of reviews associated with this experiment
	feedback    []*Feedback   // List of feedback associated with this experiment
}

type ExperimentPage struct {
	Page
	Experiments []*Experiment
}

var _ Model = (*Experiment)(nil)

//===========================================================================
// Scanning and Params
//===========================================================================

func (e *Experiment) Scan(scanner Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.Name,
		&e.Slug,
		&e.Status,
		&e.TaskID,
		&e.LLMID,
		&e.Prompts,
		&e.ModelParams,
		&e.Created,
		&e.Modified,
	)
}

func (e *Experiment) Params() []any {
	return []any{
		e.ID,
		e.Name,
		e.Slug,
		e.Status,
		e.TaskID,
		e.LLMID,
		e.Prompts,
		e.ModelParams,
		e.Created,
		e.Modified,
	}
}

// Prepare updates the ID and timestamps of the base model and also updates the slug.
func (e *Experiment) Prepare() (created bool, err error) {
	if e.Slug == "" && e.Name != "" {
		e.Slug = slugify.Slugify(e.Name)
	}
	return e.BaseModel.Prepare()
}

//===========================================================================
// Helper Methods
//===========================================================================

// IsRunnable returns true if the experiment is in a state that allows it to be run and
// if it has the required properties set to execute a run. If an experiment is not runnable,
// an error is returned that describes why the experiment cannot be run.
func (e *Experiment) IsRunnable() (bool, error) {
	if e.Status != enum.ExperimentStatusReady {
		return false, errors.ErrNotRunnableState
	}

	if e.LLMID.IsZero() {
		return false, errors.ErrMissingLLM
	}

	// TODO: process prompts to determine if they wil work with test case context.
	if len(e.Prompts) == 0 {
		return false, errors.ErrMissingPrompts
	}

	if len(e.TestCaseIDs) == 0 {
		return false, errors.ErrNoTestCases
	}

	return true, nil
}

//===========================================================================
// Associations
//===========================================================================

func (e *Experiment) SetTask(task *Task) {
	e.task = task
	if task != nil {
		e.TaskID = task.ID
	}
}

func (e *Experiment) GetTask() (*Task, error) {
	if e.task == nil {
		return nil, errors.ErrMissingAssociation
	}
	return e.task, nil
}

func (e *Experiment) SetLLM(llm *LLM) {
	e.llm = llm
	if llm != nil {
		e.LLMID = llm.ID
	}
}

func (e *Experiment) GetLLM() (*LLM, error) {
	if e.llm == nil {
		return nil, errors.ErrMissingAssociation
	}
	return e.llm, nil
}

func (e *Experiment) SetTestCases(testCases []*TestCase) {
	e.testCases = testCases
	if len(testCases) > 0 {
		e.TestCaseIDs = make([]ulid.ULID, len(testCases))
		for i, tc := range testCases {
			e.TestCaseIDs[i] = tc.ID
		}
	}
}

func (e *Experiment) GetTestCases() ([]*TestCase, error) {
	if len(e.testCases) == 0 {
		return nil, errors.ErrMissingAssociation
	}
	return e.testCases, nil
}

func (e *Experiment) SetRuns(runs []*Run) {
	e.runs = runs
}

func (e *Experiment) Runs() []*Run {
	return e.runs
}

// Returns the latest run for the experiment, or nil if there are no runs.
func (e *Experiment) CurrentRun() *Run {
	if len(e.runs) == 0 {
		return nil
	}

	// NOTE: this assumes runs are sorted by Created descending.
	return e.runs[0]
}

func (e *Experiment) SetGenerations(generations []*Generation) {
	e.generations = generations
}

func (e *Experiment) SetReviews(reviews []*Review) {
	for _, review := range reviews {
		review.testCases = int64(len(e.TestCaseIDs))
	}

	e.reviews = reviews
	if e.feedback != nil {
		e.computeReviewProgress()
	}
}

func (e *Experiment) Reviews() ([]*Review, error) {
	if len(e.reviews) == 0 {
		return nil, errors.ErrMissingAssociation
	}
	return e.reviews, nil
}

func (e *Experiment) SetFeedback(feedback []*Feedback) {
	e.feedback = feedback
	if e.reviews != nil {
		e.computeReviewProgress()
	}
}

func (e *Experiment) Feedback() ([]*Feedback, error) {
	if len(e.feedback) == 0 {
		return nil, errors.ErrMissingAssociation
	}
	return e.feedback, nil
}

// computeReviewProgress computes the progress of each review based on the feedback
// models associated with the experiment.
//
// TODO: this is a simple metric, if a user has provided any feedback for a test case,
// we consider that test case "completed". In the future, we may want to consider
// more complex metrics, such as requiring feedback for all criteria, or requiring
// a minimum number of criteria to be scored.
func (e *Experiment) computeReviewProgress() {
	if e.reviews == nil || e.feedback == nil {
		return
	}

	completed := make(map[ulid.ULID]int64, len(e.reviews))
	for _, fb := range e.feedback {
		if len(fb.Scores) > 0 {
			completed[fb.UserID]++
		}
	}

	for _, review := range e.reviews {
		review.completed = completed[review.UserID]
	}
}
