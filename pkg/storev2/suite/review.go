package suite

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

// NewReview returns a review row for conformance tests.
func NewReview() *models.Review {
	return &models.Review{
		ExperimentID: ExperimentID,
		UserID:       UserAID,
		Status:       enum.ReviewStatusInvited,
	}
}

// UpdateReview mutates a review row for update roundtrip tests.
func UpdateReview(r *models.Review) {
	r.Status = enum.ReviewStatusInProgress
}
