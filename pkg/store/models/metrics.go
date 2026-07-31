package models

import (
	"database/sql"
	"database/sql/driver"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/endeavor/pkg/slugify"
)

// Metric evaluates one aspect of a task. Metric slugs are unique within the owning
// task, not globally; retrieve and list by slug must scope to task_id. Prepare
// slugifies names without database collision checks.
type Metric struct {
	tidal.BaseModel
	TaskID      ulid.ULID       // The ID of the task this metric belongs to
	Name        string          // The name of the metric as provided by the user
	Slug        string          // Slug for URLs and lookups (must be globally unique)
	Description sql.NullString  // A short description of the metric (often used as help text)
	Icon        sql.NullString  // The icon to use for the metric
	Scoring     scoring.Scoring // How the metric is measured (e.g. boolean, Likert)
	Widget      enum.Widget     // The type of widget to use for collecting feedback (e.g. stars, thumbs, dropdown, radio buttons, etc)
	Options     Options         // The options available for this metric (if applicable)
	MaxScore    float64         // The maximum score possible for this metric (if applicable)
	MinScore    float64         // The minimum score possible for this metric (if applicable)
	Step        float64         // The step value for this metric (if applicable)
	System      bool            // Whether the metric is a system metric (e.g. computed by the system)
	SystemID    sql.NullInt16   // The unique id of the system metric (if applicable) to load the computed metric.

	// Associations
	Task     *Task  // The task this metric belongs to
	TaskSlug string // The slug of the task this metric belongs to (alternative to TaskID)
}

type Option struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Icon  string  `json:"icon"`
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

var metricFields = [16]string{
	"id",
	"task_id",
	"name",
	"slug",
	"description",
	"icon",
	"scoring",
	"widget",
	"options",
	"max_score",
	"min_score",
	"step",
	"is_system",
	"system_id",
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
		&m.Icon,
		&m.Scoring,
		&m.Widget,
		&m.Options,
		&m.MaxScore,
		&m.MinScore,
		&m.Step,
		&m.System,
		&m.SystemID,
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
			{Name: "icon", Value: m.Icon},
			{Name: "scoring", Value: m.Scoring},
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
			{Name: "icon", Value: m.Icon},
			{Name: "scoring", Value: m.Scoring},
			{Name: "widget", Value: m.Widget},
			{Name: "options", Value: m.Options},
			{Name: "max_score", Value: m.MaxScore},
			{Name: "min_score", Value: m.MinScore},
			{Name: "step", Value: m.Step},
			{Name: "is_system", Value: m.System},
			{Name: "system_id", Value: m.SystemID},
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

	if m.Scoring == scoring.Unknown {
		err = errors.Join(err, errors.ErrMissingMetricScoring)
	}

	err = joinValidation(err,
		requireFiniteFloat64(m.MaxScore),
		requireFiniteFloat64(m.MinScore),
		requireFiniteFloat64(m.Step),
	)

	if m.Options != nil {
		for _, option := range m.Options {
			err = joinValidation(err, requireFiniteFloat64(option.Value))
		}
	}

	// New metrics must be associated with a task. Updates identify the existing
	// metric by ID and do not modify its task association.
	if op == tidal.Create && m.TaskID.IsZero() && m.TaskSlug == "" {
		err = errors.Join(err, errors.ErrMissingTaskIdentifier)
	}

	return err
}

func (o *Options) Scan(src any) error {
	var j fields.JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(&o)
}

func (o Options) Value() (driver.Value, error) {
	if o == nil {
		return nil, nil
	}
	var j fields.JSONB
	if err := j.MarshalFrom(o); err != nil {
		return nil, err
	}
	return j.Value()
}

//=============================================================================
// Equality and Comparison
//=============================================================================

// Equal reports whether two Option values are field-for-field identical.
func (o Option) Equal(other Option) bool {
	return o.Label == other.Label && o.Value == other.Value && o.Icon == other.Icon
}

// Equal reports whether two Options slices are set-equivalent (order-independent).
func (o Options) Equal(other Options) bool {
	if o == nil || other == nil {
		return o == nil && other == nil
	}
	if len(o) != len(other) {
		return false
	}
	matched := make([]bool, len(other))
	for _, a := range o {
		found := false
		for i, b := range other {
			if matched[i] {
				continue
			}
			if a.Equal(b) {
				matched[i] = true
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// Equal reports whether two Metric values are field-for-field identical,
// excluding in-memory association fields.
func (m *Metric) Equal(other *Metric) bool {
	if m == nil || other == nil {
		return m == other
	}
	return m.BaseModel.Equal(other.BaseModel) &&
		m.TaskID == other.TaskID &&
		m.Name == other.Name &&
		m.Slug == other.Slug &&
		m.Description == other.Description &&
		m.Icon == other.Icon &&
		m.Scoring == other.Scoring &&
		m.Widget == other.Widget &&
		m.MaxScore == other.MaxScore &&
		m.MinScore == other.MinScore &&
		m.Step == other.Step &&
		m.System == other.System &&
		m.SystemID == other.SystemID &&
		m.Options.Equal(other.Options)
}

//============================================================================
// Resource
//============================================================================

func (m *Metric) Resource() resource.Resource {
	return resource.Metric
}

func (m *Metric) Identifiers() []sql.NamedArg {
	if !m.ID.IsZero() {
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
		}
	}

	if m.Slug != "" {
		return []sql.NamedArg{
			{Name: "slug", Value: m.Slug},
		}
	}

	// Store should return an error if no identifier is provided.
	return nil
}

func (m *Metric) SetIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		m.ID = id
	case string:
		m.Slug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}

func (m *Metric) SetTaskIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		m.TaskID = id
	case string:
		m.TaskSlug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}
