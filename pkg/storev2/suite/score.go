package suite

import (
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// NewScore returns a score row for conformance tests.
func NewScore() *models.Score {
	return &models.Score{
		ReviewerID:   UserAID,
		GenerationID: GenerationID,
		MetricID:     MetricID,
		Score:        0.9,
	}
}

// UpdateScore mutates a score row for update roundtrip tests.
func UpdateScore(sc *models.Score) {
	sc.ReviewID = ulid.NullULID{ULID: ExperimentID, Valid: true}
	sc.Score = 0.7
}
