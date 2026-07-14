package api

import "go.rtnl.ai/endeavor/pkg/store/models"

type Metric struct{}

func (m *Metric) Model() (out *models.Metric, err error) {
	return nil, nil
}

func (m *Metric) Validate(create bool) (err error) {
	return err
}
