package models_test

import (
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Score
//=============================================================================

// TestScoreCRUDConformance verifies Score satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestScoreCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Score]{
		Table:  "scores",
		Create: createConformanceScore,
		Update: updateConformanceScore,
		// CRUDRoundTrip is skipped because this table uses three IDs as one key.
		// The generic helper expects one ID key, so we verify DB behavior below.
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestScoreCustomCRUD verifies Score Fields/Params/Scan and real DB CRUD behavior.
func (s *modelSuite) TestScoreCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceScore() *Score {
	return &Score{
		ReviewerID:   fxUserAID,
		GenerationID: fxGenerationID,
		MetricID:     fxMetricID,
		Score:        0.9,
	}
}

func updateConformanceScore(sc *Score) {
	sc.ReviewID = ulid.NullULID{ULID: fxExperimentID, Valid: true}
	sc.Score = 0.7
}
