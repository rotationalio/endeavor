package evaluation

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

//============================================================================
// Flesch Reading Ease Computed Metric
//============================================================================

type FleschReadingEase struct{}

var _ ComputedMetric = (*FleschReadingEase)(nil)

func (f *FleschReadingEase) SystemID() int16 {
	return FKReadingEaseID
}

func (f *FleschReadingEase) Model() *models.Metric {
	return &models.Metric{
		Name: "Flesch Reading Ease",
		Description: sql.NullString{
			String: "The Flesch Reading Ease is a readability score that indicates how easy or difficult a text is to read. The score ranges from 0 to 100, with higher scores indicating easier readability.", Valid: true,
		},
		Scoring: scoring.Numeric,
		Icon: sql.NullString{
			String: "fas fa-fw fa-book-open", Valid: true,
		},
		MaxScore: 100,
		MinScore: 0.0,
		System:   true,
		SystemID: sql.NullInt16{Int16: FKReadingEaseID, Valid: true},
	}
}

func (f *FleschReadingEase) Score(generation *models.Generation) (float64, error) {
	return 0.0, errors.ErrNotImplemented
}

//============================================================================
// Flesch Kincaid Grade Level Computed Metric
//============================================================================

type FleschKincaidGradeLevel struct{}

var _ ComputedMetric = (*FleschKincaidGradeLevel)(nil)

func (f *FleschKincaidGradeLevel) SystemID() int16 {
	return FKGradeLevelID
}

func (f *FleschKincaidGradeLevel) Model() *models.Metric {
	return &models.Metric{
		Name: "Flesch-Kincaid Grade Level",
		Description: sql.NullString{
			String: "The Flesch-Kincaid Grade Level is a readability score that corresponds to the U.S. grade level required to understand the text. A lower score indicates easier readability, while a higher score indicates difficult to understand text.", Valid: true,
		},
		Scoring: scoring.Numeric,
		Icon: sql.NullString{
			String: "fas fa-fw fa-graduation-cap", Valid: true,
		},
		MaxScore: 24,
		MinScore: 0.0,
		System:   true,
		SystemID: sql.NullInt16{Int16: FKGradeLevelID, Valid: true},
	}
}

func (f *FleschKincaidGradeLevel) Score(generation *models.Generation) (float64, error) {
	return 0.0, errors.ErrNotImplemented
}
