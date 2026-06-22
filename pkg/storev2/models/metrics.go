package models

import (
	"database/sql"
	"database/sql/driver"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

// Metric evaluates one aspect of a task. Metric slugs are unique within the owning
// task, not globally; retrieve and list by slug must scope to task_id. Prepare
// slugifies names without database collision checks.
type Metric struct {
	tidal.BaseModel
	TaskID      ulid.ULID       // The ID of the task this metric belongs to
	Name        string          // The name of the metric as provided by the user
	Slug        string          // Task-local slug for URLs and lookups (unique per task_id, not global)
	Description sql.NullString  // A short description of the metric (often used as help text)
	Type        enum.MetricType // How the metric is measured (e.g. boolean, Likert)
	Widget      enum.Widget     // The type of widget to use for collecting feedback (e.g. stars, thumbs, dropdown, radio buttons, etc)
	Options     *Options        // The options available for this metric (if applicable) a map of name to score value
	MaxScore    float64         // The maximum score possible for this metric (if applicable)
	MinScore    float64         // The minimum score possible for this metric (if applicable)
	Step        float64         // The step value for this metric (if applicable)

	// Associations
	Task *Task // The task this metric belongs to
}

type Option struct {
	Label string
	Value float64
	Icon  string
}

type Options []Option

var (
	_ tidal.Model     = (*Metric)(nil)
	_ tidal.Preparer  = (*Metric)(nil)
	_ tidal.Validator = (*Metric)(nil)
)

//===========================================================================
// Database Methods
//===========================================================================

var metricFields = [13]string{
	"id",
	"task_id",
	"name",
	"slug",
	"description",
	"type",
	"widget",
	"options",
	"max_score",
	"min_score",
	"step",
	"created",
	"modified",
}

func (m *Metric) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.TaskID,
		&m.Name,
		&m.Slug,
		&m.Description,
		&m.Type,
		&m.Widget,
		&m.Options,
		&m.MaxScore,
		&m.MinScore,
		&m.Step,
		&m.Created,
		&m.Modified,
	)
}

func (m *Metric) Fields(_ tidal.Operation) []string {
	return metricFields[:]
}

func (m *Metric) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "name", Value: m.Name},
			{Name: "slug", Value: m.Slug},
			{Name: "description", Value: m.Description},
			{Name: "type", Value: m.Type},
			{Name: "widget", Value: m.Widget},
			{Name: "options", Value: m.Options},
			{Name: "max_score", Value: m.MaxScore},
			{Name: "min_score", Value: m.MinScore},
			{Name: "step", Value: m.Step},
			{Name: "modified", Value: m.Modified},
			{Name: "id", Value: m.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
			{Name: "task_id", Value: m.TaskID},
			{Name: "name", Value: m.Name},
			{Name: "slug", Value: m.Slug},
			{Name: "description", Value: m.Description},
			{Name: "type", Value: m.Type},
			{Name: "widget", Value: m.Widget},
			{Name: "options", Value: m.Options},
			{Name: "max_score", Value: m.MaxScore},
			{Name: "min_score", Value: m.MinScore},
			{Name: "step", Value: m.Step},
			{Name: "created", Value: m.Created},
			{Name: "modified", Value: m.Modified},
		}
	}
}

func (m *Metric) Prepare(op tidal.Operation) {
	m.BaseModel.Prepare(op)

	if m.Slug == "" && m.Name != "" {
		m.Slug = slugify.Slugify(m.Name)
	}
}

func (m *Metric) Validate(_ tidal.Operation) (err error) {
	if m.Slug == "" {
		err = errors.Join(err, errors.ErrEmptySlug)
	}

	if m.Type == enum.MetricTypeUnknown {
		err = errors.Join(err, errors.ErrMissingMetricType)
	}

	return err
}

func (o *Options) Scan(src any) error {
	var j fields.JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(o)
}

func (o *Options) Value() (driver.Value, error) {
	if o == nil {
		return nil, nil
	}
	var j fields.JSONB
	if err := j.MarshalFrom(o); err != nil {
		return nil, err
	}
	return j.Value()
}
