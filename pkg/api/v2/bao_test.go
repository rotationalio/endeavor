package api_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

// =============================================================================
// BAO Validation
// =============================================================================
func TestBAOValidate(t *testing.T) {
	t.Run("No read only fields on create", func(t *testing.T) {
		b := &api.BAO{
			ID:         ulid.Make(),
			Objectives: "Test objectives",
			Created:    time.Now(),
			Modified:   time.Now(),
		}
		err := b.Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 3)
	})
	t.Run("Create requires objectives", func(t *testing.T) {
		err := (&api.BAO{}).Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 1)
	})

	t.Run("Update requires an ID", func(t *testing.T) {
		err := (&api.BAO{Objectives: "Test objectives"}).Validate(false)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 1)
	})
}

// =============================================================================
// BAO Model Round Trip
// =============================================================================
func TestBAOModelRoundTrip(t *testing.T) {
	store := &models.BAO{
		Objectives: "Test objectives",
	}
	store.ID = ulid.Make()

	out := api.NewBAO(store)
	require.Equal(t, "Test objectives", out.Objectives)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, suite.EqualBAO(store, back))
}
