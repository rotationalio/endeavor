package api

import (
	"log"
	"time"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Experiment struct {
	ID          ulid.ULID `json:"id,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Tasks       []*Task   `json:"tasks"`
	NumRuns     int       `json:"num_runs,omitempty"`
	Created     time.Time `json:"created,omitempty"`
	Modified    time.Time `json:"modified,omitempty"`
}

// TODO: Add pagination
type ExperimentList struct {
	Experiments []*Experiment `json:"experiments"`
}

// Convert the model to the API type
func NewExperiment(e *models.Experiment) (experiment *Experiment, err error) {
	experiment = &Experiment{
		ID:          e.ID,
		Name:        e.Name,
		Description: e.Description,
		NumRuns:     e.NumRuns(),
		Created:     e.Created,
		Modified:    e.Modified,
	}

	var tasks []*models.Task
	if tasks, err = e.Tasks(); err != nil {
		log.Printf("error fetching tasks for experiment %s: %v", e.ID, err)
		return nil, err
	}

	experiment.Tasks = make([]*Task, 0, len(tasks))
	for _, t := range tasks {
		if m, verr := NewTask(t); verr != nil {
			return nil, verr
		} else {
			experiment.Tasks = append(experiment.Tasks, m)
		}
	}
	return experiment, nil
}

func NewExperimentList(experiments []*models.Experiment) (out *ExperimentList, err error) {
	out = &ExperimentList{
		Experiments: make([]*Experiment, 0, len(experiments)),
	}

	for _, e := range experiments {
		out.Experiments = append(out.Experiments, &Experiment{
			ID:          e.ID,
			Name:        e.Name,
			Description: e.Description,
			NumRuns:     e.NumRuns(),
			Created:     e.Created,
			Modified:    e.Modified,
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
		Name:        e.Name,
		Description: e.Description,
	}

	if len(e.Tasks) > 0 {
		tasks := make([]*models.Task, 0, len(e.Tasks))
		for _, t := range e.Tasks {
			if m, verr := t.Model(); verr != nil {
				return nil, verr
			} else {
				tasks = append(tasks, m)
			}
		}
		model.SetTasks(tasks)
	}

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

	if e.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	// Should be at least one task
	if len(e.Tasks) == 0 {
		err = ValidationError(err, MissingField("tasks"))
	}

	for i, t := range e.Tasks {
		if verr := t.Validate(create); verr != nil {
			err = ValidationError(err, IncorrectFieldAtIndex("tasks", i, verr.Error()))
		}
	}

	return err
}
