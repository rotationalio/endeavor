package api_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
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

	t.Run("Create requires a valid slug", func(t *testing.T) {
		err := (&api.Agent{
			Name:        "Test Agent",
			Description: "Test Description",
			Slug:        "invalid/slug",
		}).Validate(true)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 1)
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

	t.Run("Update rejects read only fields", func(t *testing.T) {
		a := &api.Agent{
			ID:          ulid.Make(),
			Name:        "Test Agent",
			Description: "Test Description",
			Created:     time.Now(),
			Modified:    time.Now(),
			UsageID:     ulid.Make(),
		}
		err := a.Validate(false)
		require.Error(t, err)
		var verr errors.ValidationErrors
		require.ErrorAs(t, err, &verr)
		require.Len(t, verr, 3)
	})
}

// =============================================================================
// Agent Model Round Trip
// =============================================================================
func TestAgentModelRoundTrip(t *testing.T) {
	store := &models.Agent{
		Name:        "Test Agent",
		Description: sql.NullString{String: "Test Description", Valid: true},
	}
	store.ID = ulid.Make()

	out := api.NewAgent(store)
	require.Equal(t, "Test Agent", out.Name)
	require.Equal(t, "Test Description", out.Description)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, suite.EqualAgent(store, back))
}

// =============================================================================
// Agent List Wrappers
// =============================================================================
func TestAgentListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 10, Offset: 3}
	list := api.NewAgentList([]*models.Agent{{Name: "Test Agent"}}, query)

	require.NotNil(t, list.Page)
	require.Equal(t, 10, list.Page.PageSize)
	require.Equal(t, 3, list.Page.Offset)
	require.Len(t, list.Agents, 1)
}
