package models

import (
	"os"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/slug"
	"go.rtnl.ai/ulid"
)

// An Experiment is a fixed configuration of prompt templates, model, and parameters
// in order to evaluate the performance of a task. In general, an experiment's
// configuration should not be modified in order to maintain the integrity of the
// results. Instead, a new experiment is created with a different configuration.
// Experiments can be promoted to a production state after feedback is provided.
type Experiment struct {
	BaseModel
	Name          string                `json:"name"`           // Name of the experiment
	Slug          string                `json:"slug"`           // Slug for reference in URLs
	TaskID        ulid.ULID             `json:"task_id"`        // The ID of the task this experiment belongs to
	LLMID         ulid.ULID             `json:"llm_id"`         // The ID of the model used in this experiment
	Prompts       Prompts               `json:"prompts"`        // Prompts used for the experiment
	ModelParams   ModelParameters       `json:"model_params"`   // Parameters passed to the model
	TestCaseIDs   []ulid.ULID           `json:"test_case_ids"`  // List of test case IDs associated with this experiment
	RunIDs        []ulid.ULID           `json:"run_ids"`        // List of run IDs associated with this experiment
	GenerationIDs []ulid.ULID           `json:"generation_ids"` // List of generation IDs associated with this experiment
	Status        enum.ExperimentStatus `json:"status"`         // Status of the experiment (e.g. draft, ready, active, archived)
	task          *Task                 // The task this experiment belongs to
	llm           *LLM                  // The model used in this experiment
	testCases     []*TestCase           // List of test cases associated with this experiment
	runs          []*Run                // List of runs associated with this experiment
	generations   []*Generation         // List of generations associated with this experiment
	reviews       []*Review             // List of reviews associated with this experiment
	feedback      []*Feedback           // List of feedback associated with this experiment
}

// Create a readable slug that includes some randomness from the ID to reduce the
// probability of collisions.
func (e *Experiment) MakeSlug() {
	e.Slug = slug.Make(e.Name + "-" + e.ID.String()[22:26])
}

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

// A Run represents the execution of an experiment with respect to test cases.
type Run struct {
	BaseModel
	ExperimentID        ulid.ULID            `json:"experiment_id"`                  // The ID of the experiment this run belongs to
	TestCaseIDs         []ulid.ULID          `json:"test_case_ids"`                  // List of test case IDs associated with this run
	GenerationIDs       []ulid.ULID          `json:"generation_ids"`                 // Results of each test case in the run
	Status              enum.TaskStatus      `json:"status"`                         // Status of the run (e.g. created, running, completed)
	InputTokens         int64                `json:"input_tokens,omitempty"`         // Number of input tokens used in the run
	OutputTokens        int64                `json:"output_tokens,omitempty"`        // Number of output tokens generated in the run
	TotalCost           float64              `json:"total_cost,omitempty"`           // Total cost of the run in USD
	EnergyCost          float64              `json:"energy_cost,omitempty"`          // Total energy cost of the run in kWh
	InferenceLatency    time.Duration        `json:"inference_latency,omitempty"`    // Latency of the inference process
	TotalGenerations    int64                `json:"total_generations,omitempty"`    // Total number of successful generations in the run
	FailedGenerations   int64                `json:"failed_generations,omitempty"`   // Total number of failed generations in the run
	CanceledGenerations int64                `json:"canceled_generations,omitempty"` // The total number of canceled generations in the run
	Scores              StatsScores[float64] `json:"scores,omitempty"`               // Aggregated computed metrics for the run (by metric) including NLP tasks
	experiment          *Experiment
	testCases           []*TestCase
}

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

// An LLM is used to generate outputs for a test case.
type LLM struct {
	BaseModel
	Name              string          `json:"name"`                          // Name of the model
	Description       string          `json:"description"`                   // Brief description of the model
	Provider          string          `json:"provider"`                      // The provider used to access the model (e.g. OpenRouter, HuggingFace, etc.)
	Author            string          `json:"author"`                        // The author of the model (e.g. OpenAI, Google, etc.)
	DatePublished     time.Time       `json:"date_published"`                // Date the model was published
	LicenseTerms      string          `json:"license_terms,omitempty"`       // License terms for the model
	Slug              string          `json:"slug"`                          // Slug name used to identify the model in the provider's API
	Endpoint          string          `json:"endpoint,omitempty"`            // The endpoint for the model API for custom models
	APIKeyRef         string          `json:"api_key_ref,omitempty"`         // Reference to the API key used to access the model
	NumParameters     string          `json:"num_parameters,omitempty"`      // String representing the number of parameters in the model
	VocabSize         string          `json:"vocab_size,omitempty"`          // String representing the size of the model's vocabulary
	ContextSize       string          `json:"context_size,omitempty"`        // String representing the context size of the model
	InputCost         float64         `json:"input_cost,omitempty"`          // Cost per million input tokens in USD
	OutputCost        float64         `json:"output_cost,omitempty"`         // Cost per million output tokens in USD
	TokensPerMinute   int64           `json:"tokens_per_minute,omitempty"`   // Allowed tokens per minute for the model
	RequestsPerMinute int64           `json:"requests_per_minute,omitempty"` // Allowed requests per minute for the model
	parameters        ModelParameters // Cached generation parameters for the model
	apiKey            *string         // Cached API key for accessing the model
}

func (m *LLM) SetParameters(params ModelParameters) {
	m.parameters = params
}

func (m *LLM) GetParameters() ModelParameters {
	if m.parameters == nil {
		return make(ModelParameters)
	}
	return m.parameters
}

func (m *LLM) APIKey() string {
	if m.apiKey == nil {
		if apiKey, ok := os.LookupEnv(m.APIKeyRef); ok {
			m.apiKey = &apiKey
		} else {
			return ""
		}
	}
	return *m.apiKey
}

type ModelParameters map[string]any
type MessagePrompt []*ChatMessage

func (m MessagePrompt) Messages() []*ai.ChatMessage {
	messages := make([]*ai.ChatMessage, 0, len(m))
	for _, msg := range m {
		messages = append(messages, &ai.ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}
	return messages
}

type ChatMessage struct {
	Role    enum.RoleType `json:"role"`    // The role of the message (e.g. user, assistant)
	Content string        `json:"content"` // The content of the message
}
