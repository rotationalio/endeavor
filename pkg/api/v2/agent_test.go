package api_test

import (
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

//=============================================================================
// Agent Validation
//=============================================================================

// TestAgentValidate verifies agent create and update validation rules.
func TestAgentValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		a := &api.Agent{
			DTO:         api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Name:        "Test Agent",
			Description: "Test Description",
		}
		validation.RequireValidationFields(t, a.Validate(http.MethodPost), "id", "created", "modified")
	})

	t.Run("Create requires a name and description", func(t *testing.T) {
		validation.RequireValidationFields(t, (&api.Agent{}).Validate(http.MethodPost), "name", "description")
	})

	t.Run("Create requires a valid slug", func(t *testing.T) {
		err := (&api.Agent{
			Name:        "Test Agent",
			Description: "Test Description",
			Slug:        "invalid/slug",
		}).Validate(http.MethodPost)
		validation.RequireValidationFields(t, err, "slug")
	})

	t.Run("No read only fields on create", func(t *testing.T) {
		var num int64 = 8
		a := &api.Agent{
			Name:        "Test Agent",
			Description: "Test Description",
			Usage:       &api.Usage{},
			Info: &api.AgentInfo{
				TaskCount:         &num,
				DeployedTaskCount: &num,
				TokenCount:        &num,
			},
		}
		validation.RequireValidationFields(t, a.Validate(http.MethodPost), "usage", "info")
	})

	t.Run("Update rejects read only fields", func(t *testing.T) {
		var num int64 = 8
		a := &api.Agent{
			Name:        "Test Agent",
			Description: "Test Description",
			Usage:       &api.Usage{},
			Info: &api.AgentInfo{
				TaskCount:         &num,
				DeployedTaskCount: &num,
				TokenCount:        &num,
			},
		}
		validation.RequireValidationFields(t, a.Validate(http.MethodPut), "usage", "info")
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

	out := api.NewAgent(store)
	require.Equal(t, "Test Agent", out.Name)
	require.Equal(t, "Test Description", out.Description)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, store.Equal(back))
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
