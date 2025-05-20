package api

import (
	"fmt"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// TODO: Add test cases to the Task API
type Task struct {
	ID             ulid.ULID       `json:"id,omitempty"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	Type           string          `json:"type"`
	PromptTemplate *PromptTemplate `json:"prompt_template"`
	Metrics        []*Metric       `json:"metrics"`
}

func NewTask(t *models.Task) *Task {
	return &Task{
		ID:             t.ID,
		Name:           t.Name,
		Description:    t.Description,
		Type:           t.Type.String(),
		PromptTemplate: NewPromptTemplate(t.PromptTemplate),
		Metrics:        NewMetricList(t.Metrics),
	}
}

func NewTaskList(tasks []*models.Task) []*Task {
	out := make([]*Task, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, NewTask(t))
	}
	return out
}

func (t *Task) Model() (model *models.Task, err error) {
	if t == nil {
		return nil, nil
	}

	model = &models.Task{
		BaseModel: models.BaseModel{
			ID: t.ID,
		},
		Name:        t.Name,
		Description: t.Description,
		Metrics:     make([]*models.Metric, 0, len(t.Metrics)),
	}

	if model.Type, err = enum.ParseTaskType(t.Type); err != nil {
		return nil, ValidationError(err, IncorrectField("type", err.Error()))
	}

	if t.PromptTemplate != nil {
		model.PromptTemplate = &models.PromptTemplate{}
		if verr := t.PromptTemplate.Model(model.PromptTemplate); verr != nil {
			return nil, verr
		}
	}

	for _, m := range t.Metrics {
		if m == nil {
			continue
		}

		metrics := &models.Metric{
			Name:        m.Name,
			Description: m.Description,
		}
		if metrics.Type, err = enum.ParseMetricType(m.Type); err != nil {
			return nil, ValidationError(err, IncorrectField("measurement", err.Error()))
		}
		model.Metrics = append(model.Metrics, metrics)
	}

	return model, nil
}

func (t *Task) Validate(create bool) (err error) {
	if create {
		if !t.ID.IsZero() {
			err = ValidationError(err, ReadOnlyField("id"))
		}
	}

	if t.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if t.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	if t.Type == "" {
		err = ValidationError(err, MissingField("type"))
	}

	if _, verr := enum.ParseTaskType(t.Type); verr != nil {
		fmt.Println("Task type:", t.Type)
		err = ValidationError(err, IncorrectField("type", verr.Error()))
	}

	if t.PromptTemplate == nil {
		err = ValidationError(err, MissingField("prompt_template"))
	} else if verr := t.PromptTemplate.Validate(create); verr != nil {
		err = ValidationError(err, IncorrectField("prompt_template", verr.Error()))
	}

	// Should have at least one metric
	if len(t.Metrics) == 0 {
		err = ValidationError(err, MissingField("metrics"))
	} else {
		for i, m := range t.Metrics {
			if verr := m.Validate(create); verr != nil {
				err = ValidationError(err, IncorrectFieldAtIndex("metrics", i, verr.Error()))
			}
		}
	}

	return err
}
