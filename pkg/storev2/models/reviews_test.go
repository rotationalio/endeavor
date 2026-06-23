package models_test

import (
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Review
//=============================================================================

// TestReviewCRUDConformance verifies Review satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestReviewCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Review]{
		Table:  "reviews",
		Create: suite.NewReview,
		Update: suite.UpdateReview,
	})
}
