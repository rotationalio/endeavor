package api

import (
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Metric struct {
	ID          ulid.ULID `json:"id,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	Created     time.Time `json:"created,omitempty"`
	Modified    time.Time `json:"modified,omitempty"`
}

type MetricList struct {
	Metrics []*Metric `json:"metrics"`
}

type MetricListQuery struct {
	PageQuery
}

func NewMetric(m *models.Metric) *Metric {
	return &Metric{
		Name:        m.Name,
		Description: m.Description,
		Type:        m.Type.String(),
	}
}

func NewMetricList(ms []*models.Metric) *MetricList {
	out := &MetricList{
		Metrics: make([]*Metric, 0, len(ms)),
	}

	for _, m := range ms {
		if m == nil {
			continue
		}
		out.Metrics = append(out.Metrics, NewMetric(m))
	}
	return out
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
