package api_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// =============================================================================
// BAO Validation
// =============================================================================
func TestBAOValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		b := &api.BAO{
			DTO:        api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Objectives: "Test objectives",
		}
		errtest.RequireValidationFields(t, b.Validate(true), "id", "created", "modified")
	})
	t.Run("create requires objectives", func(t *testing.T) {
		errtest.RequireValidationFields(t, (&api.BAO{}).Validate(true), "objectives")
	})

	t.Run("update requires objectives", func(t *testing.T) {
		errtest.RequireValidationFields(t, (&api.BAO{}).Validate(false), "objectives")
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
	require.True(t, store.Equal(back))
}
