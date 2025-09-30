package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

// A single evaluation criterion to assess the output of a task.
type Criterion struct {
	Name        string          // Name of the evaluation criterion provided by the user
	Description string          // Brief description of the evaluation criterion (often used as help text)
	Type        enum.MetricType // How the metric is measured (e.g. boolean, likert)
	Widget      enum.Widget     // The type of widget to use for collecting feedback (e.g. stars, thumbs, dropdown, radio buttons, etc)
	Options     []Option        // The options available for this criterion (if applicable) a map of name to score value
	MaxScore    float64         // The maximum score possible for this criterion (if applicable)
	MinScore    float64         // The minimum score possible for this criterion (if applicable)
	Step        float64         // The step value for this criterion (if applicable)
}

type Criteria []*Criterion

type Option struct {
	Label string  `json:"label"` // The label to display for this option
	Value float64 `json:"value"` // The value associated with this option
	Icon  string  `json:"icon"`  // An optional icon to display instead of a label
}

// Metric defines a single metric for evaluating the output of a task.
type Metric struct {
	BaseModel
	Criterion
	TaskID ulid.ULID // The ID of the task this metric belongs to
	task   *Task     // The task this metric belongs to
}

func (m *Metric) SetTask(task *Task) {
	m.task = task
	if task != nil {
		m.TaskID = task.ID
	}
}

func (m *Metric) Task() (*Task, error) {
	if m.task == nil {
		return nil, errors.ErrMissingAssociation
	}
	return m.task, nil
}
