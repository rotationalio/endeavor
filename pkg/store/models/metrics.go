package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/stats"
)

// Scores is a mapping of metric ID to the score value provided by the user.
type Scores map[ulid.ULID]float64

// StatsScores is a mapping of metric ID to a [stats.Statistics].
type StatsScores[T stats.Number] map[ulid.ULID]*stats.Statistics[T]

// A single evaluation criterion to assess the output of a task.
type Criterion struct {
	Name        string           // Name of the evaluation criterion provided by the user
	Description string           // Brief description of the evaluation criterion (often used as help text)
	Type        enum.MetricType  // How the metric is measured (e.g. boolean, likert)
	Computation enum.Computation // The kind of computation for automated metrics (if applicable)
	Widget      enum.Widget      // The type of widget to use for collecting feedback (e.g. stars, thumbs, dropdown, radio buttons, etc)
	Options     Options          // The options available for this criterion (if applicable) a map of name to score value
	MaxScore    float64          // The maximum score possible for this criterion (if applicable)
	MinScore    float64          // The minimum score possible for this criterion (if applicable)
	Step        float64          // The step value for this criterion (if applicable)
}

type Criteria []*Criterion

type Option struct {
	Label string  `json:"label"` // The label to display for this option
	Value float64 `json:"value"` // The value associated with this option
	Icon  string  `json:"icon"`  // An optional icon to display instead of a label
}

type Options []Option

// Metric defines a single metric for evaluating the output of a task.
type Metric struct {
	BaseModel
	Criterion
	TaskID ulid.ULID // The ID of the task this metric belongs to
	task   *Task     // The task this metric belongs to
}

type MetricPage struct {
	Page
	Metrics []*Metric
}

var _ Model = (*Metric)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (m *Metric) Scan(scanner Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.TaskID,
		&m.Name,
		&m.Description,
		&m.Type,
		&m.Computation,
		&m.Widget,
		&m.Options,
		&m.MaxScore,
		&m.MinScore,
		&m.Step,
		&m.Created,
		&m.Modified,
	)
}

func (m *Metric) Params() []any {
	return []any{
		m.ID,
		m.TaskID,
		m.Name,
		m.Description,
		m.Type,
		m.Computation,
		m.Widget,
		m.Options,
		m.MaxScore,
		m.MinScore,
		m.Step,
		m.Created,
		m.Modified,
	}
}

func (m *Metric) UpdateParams() []any {
	return []any{
		m.Name,
		m.Description,
		m.Type,
		m.Widget,
		m.Options,
		m.MaxScore,
		m.MinScore,
		m.Step,
		m.Modified,
		m.ID,
	}
}

//===========================================================================
// Associations
//===========================================================================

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

//===========================================================================
// Serialization
//===========================================================================

func (o *Options) Scan(src interface{}) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), &o)
	case []byte:
		return json.Unmarshal(v, &o)
	}

	return fmt.Errorf("cannot scan %T into options", src)
}

func (o Options) Value() (driver.Value, error) {
	return json.Marshal(o)
}

func (s *Scores) Scan(src interface{}) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), &s)
	case []byte:
		return json.Unmarshal(v, &s)
	}

	return fmt.Errorf("cannot scan %T into scores", src)
}

func (s Scores) Value() (driver.Value, error) {
	return json.Marshal(s)
}

func (s *StatsScores[T]) Scan(src any) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), &s)
	case []byte:
		return json.Unmarshal(v, &s)
	}

	return fmt.Errorf("cannot scan %T into stats scores", src)
}

func (s StatsScores[T]) Value() (driver.Value, error) {
	return json.Marshal(s)
}
