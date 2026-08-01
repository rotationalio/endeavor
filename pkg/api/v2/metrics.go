package api

import (
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Metric struct {
	DTO
	Name        string          `json:"name"`
	Slug        string          `json:"slug"`
	Description string          `json:"description"`
	Scoring     scoring.Scoring `json:"scoring"`
	Icon        string          `json:"icon,omitempty"`
	Widget      enum.Widget     `json:"widget,omitempty"`
	Options     []*Option       `json:"options,omitempty"`
	MaxScore    float64         `json:"max_score,omitempty"`
	MinScore    float64         `json:"min_score,omitempty"`
	Step        float64         `json:"step,omitempty"`
	System      bool            `json:"system,omitempty"`
	Value       *float64        `json:"value,omitempty"`
}

type SystemMetric struct {
	SystemID int16 `json:"system_id"`
}

type Option struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Icon  string  `json:"icon,omitempty"`
}

type MetricsList struct {
	Page    *paging.Page `json:"page"`
	Metrics []*Metric    `json:"metrics"`
}

type MetricListQuery struct {
	paging.PageQuery
}

func NewMetric(m *models.Metric) *Metric {
	metric := &Metric{
		DTO:         DTO{ID: m.ID, Created: m.Created.Time(), Modified: m.Modified.Time()},
		Name:        m.Name,
		Slug:        m.Slug,
		Description: stringValue(m.Description),
		Scoring:     m.Scoring,
		Icon:        m.Scoring.Icon(),
		Widget:      m.Widget,
		MaxScore:    m.MaxScore,
		MinScore:    m.MinScore,
		Step:        m.Step,
		System:      m.System,
		Value:       nil, // This comes from feedback not from the metric itself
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

func NewMetricsList(metrics []*models.Metric, query *paging.PageQuery) *MetricsList {
	out := &MetricsList{
		Page:    paging.NewPage(query),
		Metrics: make([]*Metric, 0, len(metrics)),
	}
	for _, m := range metrics {
		if m == nil {
			continue
		}
		out.Metrics = append(out.Metrics, NewMetric(m))
	}
	return out
}

func (m *Metric) URL(taskID ulid.ULID, deleted bool) string {
	switch {
	case deleted && !m.ID.IsZero():
		return "/v2/metrics/" + m.ID.String()
	case m.Slug != "":
		return "/v2/metrics/" + m.Slug
	case !m.ID.IsZero():
		return "/v2/metrics/" + m.ID.String()
	default:
		return "#undef"
	}
}

func (m *Metric) Model() (out *models.Metric, err error) {
	if m == nil {
		return nil, nil
	}

	m.Normalize()
	out = &models.Metric{
		Name:        m.Name,
		Slug:        m.Slug,
		Description: nullString(m.Description),
		Scoring:     m.Scoring,
		Widget:      m.Widget,
		MaxScore:    m.MaxScore,
		MinScore:    m.MinScore,
		Step:        m.Step,
	}

	if len(m.Options) > 0 {
		out.Options = make(models.Options, 0, len(m.Options))
		for _, o := range m.Options {
			out.Options = append(out.Options, models.Option{
				Label: o.Label,
				Value: o.Value,
				Icon:  o.Icon,
			})
		}
	}

	return out, nil
}

func (m *Metric) Validate(method string) (err error) {
	m.Normalize()
	err = m.DTO.Validate(method)

	if m.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	if m.Slug != "" {
		if verr := slugify.Validate(m.Slug); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("slug", verr.Error()))
		}
	}

	if m.Icon != "" {
		err = errors.ValidationError(err, errors.ReadOnlyField("icon"))
	}

	if m.Scoring == scoring.Unknown {
		err = errors.ValidationError(err, errors.MissingField("type"))
	}

	if m.Value != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("value"))
	}

	if len(m.Options) > 0 {
		switch m.Scoring {
		case scoring.Boolean:
			if len(m.Options) != 2 {
				err = errors.ValidationError(err, errors.IncorrectField("options", "must have 2 options for boolean metric type"))
			}
		case scoring.ThreePointLikert:
			if len(m.Options) != 3 {
				err = errors.ValidationError(err, errors.IncorrectField("options", "must have 3 options for three point likert metric type"))
			}
		case scoring.FivePointLikert:
			if len(m.Options) != 5 {
				err = errors.ValidationError(err, errors.IncorrectField("options", "must have 5 options for five point likert metric type"))
			}
		case scoring.Categorical:
			if len(m.Options) == 1 {
				err = errors.ValidationError(err, errors.IncorrectField("options", "must have at least 2 options for categorical metric type"))
			}
		case scoring.Ranking:
			if len(m.Options) == 1 {
				err = errors.ValidationError(err, errors.IncorrectField("options", "must have at least 2 options for ranking metric type"))
			}
		case scoring.Numeric:
			err = errors.ValidationError(err, errors.IncorrectField("options", "cannot specify options for numeric metric type"))
		}
	} else {
		switch m.Scoring {
		case scoring.Categorical:
			err = errors.ValidationError(err, errors.MissingField("options"))
		case scoring.Ranking:
			err = errors.ValidationError(err, errors.MissingField("options"))
		}
	}

	return err
}

func (m *Metric) Normalize() {
	if m == nil {
		return
	}

	m.Name = strings.TrimSpace(m.Name)
	m.Slug = strings.TrimSpace(m.Slug)
	m.Description = strings.TrimSpace(m.Description)
}

func (m *SystemMetric) Validate(method string) (err error) {
	return evaluation.ValidateSystemMetric(m.SystemID)
}

func (m *SystemMetric) Model() (out *models.Metric, err error) {
	return evaluation.SystemMetric(m.SystemID)
}
