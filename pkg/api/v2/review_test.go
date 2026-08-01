package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

func TestNewReview(t *testing.T) {
	review := &models.Review{
		BaseModel:    tidal.BaseModel{ID: ulid.Make()},
		ExperimentID: ulid.Make(),
		UserID:       ulid.Make(),
	}
	user := &models.User{
		BaseModel: tidal.BaseModel{ID: review.UserID},
		Name:      "Reviewer",
		Email:     "reviewer@example.com",
	}

	out := api.NewReview(review, user, 2, 3)

	require.Equal(t, review.ID, out.ID)
	require.Equal(t, review.ExperimentID, out.ExperimentID)
	require.Equal(t, user.Email, out.User.Email)
	require.Equal(t, int64(2), out.Completed)
	require.Equal(t, int64(3), out.Total)
	require.InDelta(t, 66.7, out.Percent, 0.05)
	require.Equal(t, "2/3", out.Progress)
	require.Contains(t, string(out.ProgressStyleTag()), "width: 66.7%")
}

func TestNewReviewZeroProgress(t *testing.T) {
	out := api.NewReview(&models.Review{UserID: ulid.Make()}, nil, 0, 0)

	require.Zero(t, out.Percent)
	require.Equal(t, "0/0", out.Progress)
	require.Contains(t, string(out.ProgressStyleTag()), "width: 0.0%")
}

func TestInviteReviewersValidate(t *testing.T) {
	t.Run("missing experiment", func(t *testing.T) {
		err := (&api.InviteReviewers{Reviewers: []ulid.ULID{ulid.Make()}}).Validate()
		errtest.RequireValidationFields(t, err, "experiment_id")
	})

	t.Run("empty reviewers", func(t *testing.T) {
		err := (&api.InviteReviewers{ExperimentID: ulid.Make()}).Validate()
		errtest.RequireValidationFields(t, err, "reviewers")
	})

	t.Run("invalid reviewer", func(t *testing.T) {
		err := (&api.InviteReviewers{
			ExperimentID: ulid.Make(),
			Reviewers:    []ulid.ULID{{}},
		}).Validate()
		errtest.RequireValidationFields(t, err, "reviewers")
	})

	t.Run("valid", func(t *testing.T) {
		err := (&api.InviteReviewers{
			ExperimentID: ulid.Make(),
			Reviewers:    []ulid.ULID{ulid.Make()},
		}).Validate()
		require.NoError(t, err)
	})
}
