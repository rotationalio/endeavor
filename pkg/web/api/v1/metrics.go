package api

import (
	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
)

type Metric struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

type MetricList struct {
	Metrics []*Metric `json:"metrics"`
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
