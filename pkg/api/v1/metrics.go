package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Metric struct {
	ID          ulid.ULID        `json:"id,omitempty"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Type        enum.MetricType  `json:"type"`
	Computation enum.Computation `json:"computation,omitempty"`
	Icon        string           `json:"icon,omitempty"`
	Widget      enum.Widget      `json:"widget,omitempty"`
	Options     []*Option        `json:"options,omitempty"`
	MaxScore    float64          `json:"max_score,omitempty"`
	MinScore    float64          `json:"min_score,omitempty"`
	Step        float64          `json:"step,omitempty"`
	Value       *float64         `json:"value,omitempty"`
	Created     time.Time        `json:"created"`
	Modified    time.Time        `json:"modified"`
}

type Option struct {
	Label string  `json:"label"` // The label to display for this option
	Value float64 `json:"value"` // The value associated with this option
	Icon  string  `json:"icon"`  // An optional icon to display instead of a label
}

type MetricList struct {
	Page    *Page     `json:"page"`
	Metrics []*Metric `json:"metrics"`
}

type MetricListQuery struct {
	PageQuery
}

func NewMetric(m *models.Metric) *Metric {
	metric := &Metric{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		Type:        m.Type,
		Computation: m.Computation,
		Widget:      m.Widget,
		Icon:        m.Type.Icon(),
		MaxScore:    m.MaxScore,
		MinScore:    m.MinScore,
		Step:        m.Step,
		Value:       nil, // This needs to come from feedback, not the metric itself
		Created:     m.Created,
		Modified:    m.Modified,
	}

	if len(m.Options) > 0 {
		metric.Options = make([]*Option, 0, len(m.Options))
		for _, o := range m.Options {
			metric.Options = append(metric.Options, &Option{
				Label: o.Label,
				Value: o.Value,
				Icon:  o.Icon,
			})
		}
	}

	return metric
}

func NewMetricList(page *models.MetricPage) (out *MetricList, err error) {
	out = &MetricList{
		Metrics: make([]*Metric, 0, len(page.Metrics)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Metrics)); err != nil {
		return nil, err
	}

	for _, m := range page.Metrics {
		if m == nil {
			continue
		}
		out.Metrics = append(out.Metrics, NewMetric(m))
	}
	return out, nil
}

func (m *Metric) Model() (out *models.Metric) {
	out = &models.Metric{
		BaseModel: models.BaseModel{ID: m.ID},
		Criterion: models.Criterion{
			Name:        m.Name,
			Description: m.Description,
			Type:        m.Type,
			Computation: m.Computation,
			Widget:      m.Widget,
			MaxScore:    m.MaxScore,
			MinScore:    m.MinScore,
			Step:        m.Step,
		},
	}

	if len(m.Options) > 0 {
		out.Options = make([]models.Option, 0, len(m.Options))
		for _, o := range m.Options {
			out.Options = append(out.Options, models.Option{
				Label: o.Label,
				Value: o.Value,
				Icon:  o.Icon,
			})
		}
	}

	return out
}

func (m *Metric) Validate(create bool) (err error) {
	if !m.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if m.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if m.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	if m.Type == enum.MetricTypeUnknown {
		err = ValidationError(err, MissingField("type"))
	}

	if m.Type == enum.MetricTypeComputed && m.Computation == enum.ComputationUnknown {
		err = ValidationError(err, MissingField("computation"))
	}

	if m.Value != nil {
		err = ValidationError(err, ReadOnlyField("value"))
	}

	if !m.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}

	if !m.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}

	return err
}

// Default metrics to add to new tasks
var DefaultMetrics = []*Metric{
	{
		Name:        "Grade Level",
		Description: "The Flesch-Kincaid Grade Level of the response, which indicates the U.S. school grade level required to understand the text.",
		Type:        enum.MetricTypeComputed,
		Computation: enum.ComputationFKGL,
	},
	{
		Name:        "Reading Ease",
		Description: "The Flesch Reading Ease score of the response, which indicates how easy the text is to read. Higher scores indicate easier readability.",
		Type:        enum.MetricTypeComputed,
		Computation: enum.ComputationFRE,
	},
}
