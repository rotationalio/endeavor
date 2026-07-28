package evaluation

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

//============================================================================
// Prompt Response Coherence Computed Metric
//============================================================================

type PromptResponseCoherence struct{}

var _ ComputedMetric = (*PromptResponseCoherence)(nil)

func (p *PromptResponseCoherence) SystemID() int16 {
	return PRCoherenceID
}

func (p *PromptResponseCoherence) Model() *models.Metric {
	return &models.Metric{
		Name: "Prompt-Response Coherence",
		Description: sql.NullString{
			String: "The Prompt-Response Coherence is a similarity score that measures how well an LLMs output corresponds to the prompt given to the LLM.", Valid: true,
		},
		Scoring: scoring.Numeric,
		Icon: sql.NullString{
			String: "fas fa-fw fa-puzzle-piece", Valid: true,
		},
		MaxScore: 1.0,
		MinScore: 0.0,
		System:   true,
		SystemID: sql.NullInt16{Int16: PRCoherenceID, Valid: true},
	}
}

func (p *PromptResponseCoherence) Score(generation *models.Generation) (float64, error) {
	return 0.0, errors.ErrNotImplemented
}

//============================================================================
// Lexical Diversity Computed Metric
//============================================================================

type LexicalDiversity struct{}

var _ ComputedMetric = (*LexicalDiversity)(nil)

func (l *LexicalDiversity) SystemID() int16 {
	return LexicalDiversityID
}

func (l *LexicalDiversity) Model() *models.Metric {
	return &models.Metric{
		Name: "Lexical Diversity",
		Description: sql.NullString{
			String: "Lexical Diversity is a measure of how unique the words in a generation are. The more unique the lexical diversity, the less likely that the generation is a confabulation since LLMs trend to the average.", Valid: true,
		},
		Scoring: scoring.Numeric,
		Icon: sql.NullString{
			String: "fas fa-fw fa-hashtag", Valid: true,
		},
		MaxScore: 1.0,
		MinScore: 0.0,
		System:   true,
		SystemID: sql.NullInt16{Int16: LexicalDiversityID, Valid: true},
	}
}

func (l *LexicalDiversity) Score(generation *models.Generation) (float64, error) {
	return 0.0, errors.ErrNotImplemented
}
