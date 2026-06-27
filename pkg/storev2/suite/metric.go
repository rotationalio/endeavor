package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

// NewMetric returns a metric row for conformance tests.
func NewMetric() *models.Metric {
	return &models.Metric{
		TaskID:      TaskID,
		Name:        "Test Metric",
		Description: sql.NullString{String: "Test Description", Valid: true},
		Type:        enum.MetricTypeBoolean,
		Widget:      enum.WidgetUnknown,
		Options: &models.Options{
			{Label: "up", Value: 1},
			{Label: "down", Value: 0},
		},
		MaxScore: 1,
		MinScore: 0,
		Step:     1,
	}
}

// UpdateMetric mutates a metric row for update roundtrip tests.
func UpdateMetric(m *models.Metric) {
	m.Name = "Test Metric 2"
	m.Slug = "test-metric-2"
	m.Description = sql.NullString{String: "Test Description 2", Valid: true}
	m.Type = enum.MetricTypeFivePointLikert
	m.Widget = enum.WidgetUnknown
	m.Options = &models.Options{
		{Label: "one", Value: 1},
		{Label: "five", Value: 5},
	}
	m.MaxScore = 5
	m.MinScore = 1
	m.Step = 0.5
}
