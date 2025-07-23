package api

import (
	"errors"
	"time"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Experiment struct {
	ID           ulid.ULID         `json:"id,omitempty"`
	Name         string            `json:"name"`
	Steps        []*ExperimentStep `json:"steps"`
	NumActive    int               `json:"num_active"`
	NumCompleted int               `json:"num_completed"`
	NumFailed    int               `json:"num_failed"`
	NumResults   int               `json:"num_results"`
	Created      time.Time         `json:"created,omitempty"`
	Modified     time.Time         `json:"modified,omitempty"`
}

// ExperimentStep is a step in an experiment's pipeline.
type ExperimentStep struct {
	DisplayName string `json:"display_name"`
	Type        string `json:"type"`
	Spec        any    `json:"spec"`
}

// TODO: Add pagination
type ExperimentList struct {
	Experiments []*Experiment `json:"experiments"`
}

// Convert the model to the API type
func NewExperiment(e *models.Experiment) (experiment *Experiment, err error) {
	experiment = &Experiment{
		ID:           e.ID,
		Name:         e.Name,
		NumActive:    e.NumActive(),
		NumCompleted: e.NumCompleted(),
		NumFailed:    e.NumFailed(),
		NumResults:   e.NumResults(),
		Created:      e.Created,
		Modified:     e.Modified,
	}

	if experiment.Steps, err = NewExperimentSteps(e.Pipeline); err != nil {
		return nil, err
	}

	return experiment, nil
}

func NewExperimentSteps(pipeline *models.DAG) (steps []*ExperimentStep, err error) {
	if pipeline == nil {
		return nil, nil
	}

	iter := pipeline.Iter()
	for iter.Next() {
		step := &ExperimentStep{}
		spec := iter.Get().Spec
		switch {
		case spec.LLMCall != nil:
			var model *models.Model
			if model, err = spec.LLMCall.GetModel(); err != nil {
				return nil, err
			}
			step.DisplayName = model.Name
			step.Type = "llm_call"
			step.Spec = spec.LLMCall
		default:
			return nil, errors.New("missing spec type in experiment pipeline")
		}
		steps = append(steps, step)
	}

	return steps, nil
}

func NewExperimentList(experiments []*models.Experiment) (out *ExperimentList, err error) {
	out = &ExperimentList{
		Experiments: make([]*Experiment, 0, len(experiments)),
	}

	for _, e := range experiments {
		out.Experiments = append(out.Experiments, &Experiment{
			ID:       e.ID,
			Name:     e.Name,
			Created:  e.Created,
			Modified: e.Modified,
		})
	}

	return out, nil
}

// Convert the API type to the database model
func (e *Experiment) Model() (model *models.Experiment, err error) {
	if e == nil {
		return nil, nil
	}

	model = &models.Experiment{
		BaseModel: models.BaseModel{
			ID:       e.ID,
			Created:  e.Created,
			Modified: e.Modified,
		},
		Name: e.Name,
	}

	// Convert the experiment steps to the backend model
	dag := &models.DAG{}
	for _, step := range e.Steps {
		if step == nil {
			continue
		}

		switch step.Type {
		case "llm_call":
			if llmCall, ok := step.Spec.(*models.LLMCall); ok {
				dag.AddLLMCall(nil, llmCall)
			} else {
				return nil, errors.New("could not convert experiment step spec to LLMCall")
			}
		default:
			return nil, errors.New("unknown experiment step type: " + step.Type)
		}
	}
	model.Pipeline = dag
	return model, nil
}

// Validate an experiment
func (e *Experiment) Validate(create bool) (err error) {
	if create && !e.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if e.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	return err
}
