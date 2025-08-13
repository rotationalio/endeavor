package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Metric struct {
	ID          ulid.ULID `json:"id,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	Created     time.Time `json:"created"`
	Modified    time.Time `json:"modified"`
}

type MetricList struct {
	Page    *Page     `json:"page"`
	Metrics []*Metric `json:"metrics"`
}

type MetricListQuery struct {
	PageQuery
}

func NewMetric(m *models.Metric) *Metric {
	return &Metric{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		Type:        m.Type.String(),
		Created:     m.Created,
		Modified:    m.Modified,
	}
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

func (m *Metric) Model() (out *models.Metric, err error) {
	out = &models.Metric{
		BaseModel: models.BaseModel{
			ID:       m.ID,
			Created:  m.Created,
			Modified: m.Modified,
		},
		Criterion: models.Criterion{
			Name:        m.Name,
			Description: m.Description,
		},
	}

	if out.Type, err = enum.ParseMetricType(m.Type); err != nil {
		return nil, err
	}

	return out, nil
}

func (m *Metric) Validate(create bool) (err error) {
	if m.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if m.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	if m.Type == "" {
		err = ValidationError(err, MissingField("type"))
	}

	if _, verr := enum.ParseMetricType(m.Type); verr != nil {
		err = ValidationError(err, IncorrectField("type", verr.Error()))
	}

	return err
}
