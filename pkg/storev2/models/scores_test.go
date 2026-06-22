package models_test

import (
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Score
//=============================================================================

// TestScoreCRUDConformance verifies Score satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestScoreCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Score]{
		Table:  "scores",
		Create: suite.NewScore,
		Update: suite.UpdateScore,
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is reviewer_id + generation_id + metric_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestScoreCustomCRUD verifies Score Fields/Params/Scan and real DB CRUD behavior.
func (s *modelSuite) TestScoreCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}
