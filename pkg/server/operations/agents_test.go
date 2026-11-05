package operations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

// Checks that create normalizes the shared API request before persisting it.
func TestAgentCreateValidatesAndReturnsAPIModel(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	backend.OnCreateAgent = func(agent *models.Agent) (sql.Result, error) {
		agent.ID = id
		agent.Slug = "example"
		return nil, nil
	}

	// Create an agent using the shared API request.
	out, err := Agent.Create(context.Background(), st, api.AgentCreate{
		Name: " Example ", Description: " Description ",
	})
	require.NoError(t, err)
	require.Equal(t, id, out.ID)
	require.Equal(t, "Example", out.Name)
	require.Equal(t, "example", out.Slug)
	require.Equal(t, "Description", out.Description)
}

// Checks that a field patch reads and updates the selected agent in one transaction.
func TestAgentPatchAppliesFieldsTransactionally(t *testing.T) {
	// Arrange a current record and capture the updated model at the store boundary.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	current := &models.Agent{Name: "Original", Slug: "original", Description: sql.NullString{String: "before", Valid: true}, BaseModel: tidal.BaseModel{ID: id}}
	backend.OnRetrieveAgent = func(sql.NamedArg) (*models.Agent, error) { return current, nil }
	backend.OnUpdateAgent = func(agent *models.Agent) error {
		require.Equal(t, id, agent.ID)
		require.Equal(t, "Original", agent.Name)
		require.Equal(t, "after", agent.Description.String)
		return nil
	}

	// Change only the description; all other editable fields should survive.
	description := "after"
	out, err := Agent.Patch(context.Background(), st, id.String(), api.AgentUpdate{Description: &description})

	// Confirm the output and store callback preserve identity and omitted fields.
	require.NoError(t, err)
	require.Equal(t, id, out.ID)
	require.Equal(t, "Original", out.Name)
	require.Equal(t, "after", out.Description)
	backend.AssertCalls(t, mock.RetrieveAgent, 1)
	backend.AssertCalls(t, mock.UpdateAgent, 1)
}

// Checks that an empty patch returns the current agent without updating storage.
func TestAgentPatchEmptyDoesNotWrite(t *testing.T) {
	// Arrange a retrievable record without configuring any update callback.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	current := &models.Agent{Name: "Original", Slug: "original", Description: sql.NullString{String: "before", Valid: true}, BaseModel: tidal.BaseModel{ID: id}}
	backend.OnRetrieveAgent = func(sql.NamedArg) (*models.Agent, error) { return current, nil }

	// An empty PATCH should return the current API DTO and skip persistence.
	out, err := Agent.Patch(context.Background(), st, id.String(), api.AgentUpdate{})
	require.NoError(t, err)
	require.Equal(t, id, out.ID)
	// Verify no write was attempted for the empty patch.
	backend.AssertNotCalled(t, mock.UpdateAgent)
}

// Checks that PUT detaches an omitted BAO without deleting its record.
func TestAgentPutUnlinksOmittedBAO(t *testing.T) {
	// Arrange an agent with an existing associated BAO.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	agentID, baoID := ulid.Make(), ulid.Make()
	current := &models.Agent{
		Name: "Original", Slug: "original", Description: sql.NullString{String: "before", Valid: true},
		BAOID:     ulid.NullULID{ULID: baoID, Valid: true},
		BAO:       &models.BAO{BaseModel: tidal.BaseModel{ID: baoID}, Objectives: "old objective"},
		BaseModel: tidal.BaseModel{ID: agentID},
	}
	backend.OnRetrieveAgent = func(sql.NamedArg) (*models.Agent, error) { return current, nil }
	backend.OnUpdateBAO = func(bao *models.BAO) error {
		require.Equal(t, baoID, bao.ID)
		require.False(t, bao.AgentID.Valid)
		return nil
	}
	backend.OnUpdateAgent = func(agent *models.Agent) error {
		require.Equal(t, agentID, agent.ID)
		require.Equal(t, "Replacement", agent.Name)
		require.Equal(t, "replacement description", agent.Description.String)
		require.Empty(t, agent.Slug)
		require.False(t, agent.BAOID.Valid)
		require.Nil(t, agent.BAO)
		return nil
	}

	// PUT supplies required values but omits BAO, so the association is removed.
	name, description := "Replacement", "replacement description"
	out, err := Agent.Put(context.Background(), st, agentID.String(), api.AgentUpdate{Name: &name, Description: &description})
	require.NoError(t, err)

	// Confirm the API result has no BAO and the stored BAO record was only unlinked.
	require.Nil(t, out.BAO)
	backend.AssertCalls(t, mock.UpdateBAO, 1)
	backend.AssertCalls(t, mock.DeleteBAO, 0)
}

// Checks that PUT rejects omitted required fields without writing to storage.
func TestAgentPutRejectsMissingRequiredFields(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	backend.OnRetrieveAgent = func(sql.NamedArg) (*models.Agent, error) {
		return &models.Agent{
			BaseModel: tidal.BaseModel{ID: id}, Name: "Original",
			Description: sql.NullString{String: "original description", Valid: true},
		}, nil
	}
	_, err = Agent.Put(context.Background(), st, id.String(), api.AgentUpdate{})
	validation.RequireValidationFields(t, err, "name", "description")
	backend.AssertNotCalled(t, mock.UpdateAgent)
}

// Checks that an empty store result is returned as an allocated DTO slice.
func TestAgentListReturnsNonNilEmptySlice(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	backend.OnListAgents = func(filter.ListFilter) (tidal.Cursor[*models.Agent], error) {
		return mock.SliceCursor([]*models.Agent{}), nil
	}
	out, err := Agent.List(context.Background(), st, filter.New())
	require.NoError(t, err)
	require.NotNil(t, out)
	require.Empty(t, out)
}

// Checks that delete passes a parsed ULID to the store rather than treating it as a slug.
func TestAgentDeleteResolvesULIDBeforeStore(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	backend.OnDeleteAgent = func(arg sql.NamedArg) (sql.Result, error) {
		require.Equal(t, "id", arg.Name)
		require.Equal(t, id, arg.Value)
		return nil, nil
	}
	require.NoError(t, Agent.Delete(context.Background(), st, id.String()))
	backend.AssertCalls(t, mock.DeleteAgent, 1)
}
