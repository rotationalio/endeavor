package api_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

// Verifies agent create and update validation rules.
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

// Verify that the agent model can be round-tripped through the API.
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

// Verify that the agent list wrapper correctly handles paging and agent data.
func TestAgentListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 10, Offset: 3}
	list := api.NewAgentList([]*models.Agent{{Name: "Test Agent"}}, query)

	require.NotNil(t, list.Page)
	require.Equal(t, 10, list.Page.PageSize)
	require.Equal(t, 3, list.Page.Offset)
	require.Len(t, list.Agents, 1)
}

// Checks that writable create fields, including typed BAO data, convert to the API DTO.
func TestAgentCreateAPIConvertsWritableFields(t *testing.T) {
	// Prepare a request with each supported nested BAO value.
	request := api.AgentCreate{
		Name: "agent", Description: "description",
		BAO: &api.BAOInput{
			Objectives: "objective",
			KPIs:       []api.KPI{{Criteria: "quality", Status: enum.TaskStatusCreated}},
			EndUsers:   []string{"operators"},
			Sponsor:    &api.Sponsor{Name: "Team", Email: "team@example.com"},
		},
	}
	// Convert it through the shared API request type.
	got, err := request.API()
	require.NoError(t, err)
	require.Equal(t, request.Name, got.Name)
	require.Equal(t, request.Description, got.Description)
	require.Equal(t, "objective", got.BAO.Objectives)
	require.JSONEq(t, `[{"criteria":"quality","status":"created"}]`, string(got.BAO.KPIs))
	require.Equal(t, []string{"operators"}, got.BAO.EndUsers)
	var sponsor api.Sponsor
	require.NoError(t, json.Unmarshal(got.BAO.Sponsor, &sponsor))
	require.Equal(t, "Team", sponsor.Name)
}

// Checks that PATCH keeps omitted writable values and drops response-only metadata.
func TestAgentPatchRetainsOmittedFieldsWithoutCopyingReadOnlyData(t *testing.T) {
	// Include response-only fields in the current DTO to ensure they are not copied.
	old := &api.Agent{
		DTO:  api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
		Name: "old name", Slug: "old-slug", Description: "old description",
		Usage: &api.Usage{}, Info: &api.AgentInfo{},
		BAO: &api.BAO{DTO: api.DTO{ID: ulid.Make()}, Objectives: "old objective", KPIs: api.NestedJSON(`[{"criteria":"old"}]`), EndUsers: []string{"users"}},
	}
	// Apply only a description replacement.
	description := "new description"
	got, err := (api.AgentPatch{Description: &description}).Patch(old)
	require.NoError(t, err)
	require.Equal(t, "old name", got.Name)
	require.Equal(t, "old-slug", got.Slug)
	require.Equal(t, description, got.Description)
	require.NotSame(t, old, got)
	require.True(t, got.ID.IsZero())
	require.True(t, got.Created.IsZero())
	require.True(t, got.Modified.IsZero())
	require.Nil(t, got.Usage)
	require.Nil(t, got.Info)
	require.True(t, got.BAO.ID.IsZero())
	require.Equal(t, "old objective", got.BAO.Objectives)
	require.JSONEq(t, `[{"criteria":"old","status":"unknown"}]`, string(got.BAO.KPIs))
}

// Checks that nested BAO values replace as a whole and null fields are treated as omitted.
func TestAgentPatchReplacesNestedBAOAndTreatsNullAsOmitted(t *testing.T) {
	old := &api.Agent{Name: "old", Slug: "old", Description: "old", BAO: &api.BAO{Objectives: "old objective", EndUsers: []string{"old"}}}
	var request api.AgentPatch
	require.NoError(t, json.Unmarshal([]byte(`{"name":null,"bao":{"objectives":"new","end_users":[]}}`), &request))
	got, err := request.Patch(old)
	require.NoError(t, err)
	require.Equal(t, "old", got.Name)
	require.Equal(t, "new", got.BAO.Objectives)
	require.NotNil(t, got.BAO.EndUsers)
	require.Empty(t, got.BAO.EndUsers)
}

// Checks that PUT does not carry omitted writable values forward from the current DTO.
func TestAgentPatchPutUsesZeroValuesForOmittedFields(t *testing.T) {
	// Start from a complete resource, then provide only one replacement.
	old := &api.Agent{Name: "old", Slug: "old", Description: "old", BAO: &api.BAO{Objectives: "old objective"}}
	// PUT should not preserve omitted editable values.
	name := "replacement"
	got, err := (api.AgentPatch{Name: &name}).Put(old)
	require.NoError(t, err)
	require.Equal(t, "replacement", got.Name)
	require.Empty(t, got.Slug)
	require.Empty(t, got.Description)
	require.Nil(t, got.BAO)
	require.True(t, (api.AgentPatch{}).Empty())
}
