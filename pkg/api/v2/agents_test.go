package api_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Agent Validation
//=============================================================================

// TestAgentValidate verifies agent create and update validation rules.
func TestAgentValidate(t *testing.T) {
	t.Run("Create requires a name and description", func(t *testing.T) {
		err := (&api.Agent{}).Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 2)
	})

	t.Run("No read only fields on create", func(t *testing.T) {
		a := &api.Agent{
			ID:          ulid.Make(),
			Name:        "Test Agent",
			Description: "Test Description",
			Created:     time.Now(),
			Modified:    time.Now(),
			UsageID:     ulid.Make(),
		}
		err := a.Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 4)
	})

	t.Run("Update requires an ID", func(t *testing.T) {
		a := &api.Agent{
			Name:        "Test Agent",
			Description: "Test Description",
		}
		err := a.Validate(false)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 1)
	})
}
