package models_test

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Review
//=============================================================================

// TestReviewCRUDConformance verifies Review satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestReviewCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Review]{
		Table:  "reviews",
		Create: createConformanceReview,
		Update: updateConformanceReview,
	})
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceReview() *Review {
	return &Review{
		ExperimentID: fxExperimentID,
		UserID:       fxUserAID,
		Status:       enum.ReviewStatusInvited,
	}
}

func updateConformanceReview(r *Review) {
	r.Status = enum.ReviewStatusInProgress
}
