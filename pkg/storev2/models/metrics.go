package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
	"go.rtnl.ai/x/stats"
)

type Metric struct {
	tidal.BaseModel
	TaskID      ulid.ULID       // The ID of the task this metric belongs to
	Name        string          // The name of the metric as provided by the user
	Slug        string          // The slug for reference in URLs and unique lookups.
	Description string          // A short description of the metric (often used as help text)
	Type        enum.MetricType // How the metric is measured (e.g. boolean, Likert)
	Widget      enum.Widget     // The type of widget to use for collecting feedback (e.g. stars, thumbs, dropdown, radio buttons, etc)
	Options     Options         // The options available for this metric (if applicable) a map of name to score value
	MaxScore    float64         // The maximum score possible for this metric (if applicable)
	MinScore    float64         // The minimum score possible for this metric (if applicable)
	Step        float64         // The step value for this metric (if applicable)

	// Associations
	Task *Task // The task this metric belongs to
}

// Scores is a mapping of metric ID to the score value provided by the user.
type Scores map[ulid.ULID]float64

// ScoreSummary is a mapping of metric ID to a [stats.Statistics].
type ScoreSummary map[ulid.ULID]*stats.Statistics[float64]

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

func (m *Metric) Scan(op tidal.Operation, scanner tidal.Scanner) error {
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

func (m *Metric) Fields(op tidal.Operation) []string {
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

func (m *Metric) Validate(op tidal.Operation) (err error) {
	if m.Slug == "" {
		err = errors.Join(err, errors.ErrEmptySlug)
	}

	if m.Type == enum.MetricTypeUnknown {
		err = errors.Join(err, errors.ErrMissingMetricType)
	}

	return err
}
