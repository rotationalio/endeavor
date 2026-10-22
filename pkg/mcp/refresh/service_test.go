package refresh_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	"go.rtnl.ai/endeavor/pkg/mcp/refresh"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Service Refresh
//=============================================================================

// A successful refresh loads the stored catalog, applies one combined plan,
// and does not issue a separate status update.
func TestServiceRefreshAppliesCompleteCatalogPlan(t *testing.T) {
	// Set up an enabled integration, a stored tool, and one newly discovered tool.
	integration := testIntegration()
	storage := &testStorage{
		integration: integration,
		catalog: catalog.Snapshot{
			Tools: []catalog.Tool{{
				State: catalog.State{ID: ulid.MakeSecure()},
				Name:  "stored",
			}},
		},
	}
	discovered := &catalog.Snapshot{
		Integration: catalog.Integration{ProtocolVersion: "2026-07-28"},
		Tools:       []catalog.Tool{{Name: "discovered"}},
		Resources:   []catalog.Resource{{URI: "resource://readme"}},
		Prompts:     []catalog.Prompt{{Name: "summarize"}},
	}
	service := refresh.New(storage, testDiscovery(discovered, nil), testStatus)

	// Refresh the integration through the public service boundary.
	err := service.Refresh(context.Background(), integration.ID)
	require.NoError(t, err)

	// Assert that one combined catalog plan contains every capability action.
	require.Equal(t, integration.ID, storage.appliedIntegrationID)
	require.Equal(t, []catalog.Tool{{Name: "discovered"}}, storage.appliedPlan.Tools.Create)
	require.Len(t, storage.appliedPlan.Tools.Delete, 1)
	require.Equal(t, []catalog.Resource{{URI: "resource://readme"}}, storage.appliedPlan.Resources.Create)
	require.Equal(t, []catalog.Prompt{{Name: "summarize"}}, storage.appliedPlan.Prompts.Create)
	require.Empty(t, storage.statusUpdates)
}

// A discovery failure leaves the stored catalog alone and records the mapped
// integration connection status.
func TestServiceRefreshRecordsStatusAfterDiscoveryFailure(t *testing.T) {
	// Set up an integration and a client that cannot discover its server.
	integration := testIntegration()
	storage := &testStorage{integration: integration}
	service := refresh.New(storage, testDiscovery(nil, errors.New("server unavailable")), testStatus)

	// Refresh the integration.
	err := service.Refresh(context.Background(), integration.ID)
	require.ErrorContains(t, err, "server unavailable")

	// Assert that no catalog plan was applied and failure status was persisted.
	require.True(t, storage.appliedIntegrationID.IsZero())
	require.Equal(t, []provider.Status{provider.StatusDisconnected}, storage.statusUpdates)
}

// A persistence failure after discovery does not report the integration as
// connected and records the mapped failure status.
func TestServiceRefreshRecordsStatusAfterApplyFailure(t *testing.T) {
	// Set up an integration, a discovered catalog, and a failing atomic apply.
	integration := testIntegration()
	storage := &testStorage{
		integration: integration,
		applyErr:    errors.New("database write failed"),
	}
	discovered := &catalog.Snapshot{
		Integration: catalog.Integration{ProtocolVersion: "2026-07-28"},
	}
	service := refresh.New(storage, testDiscovery(discovered, nil), testStatus)

	// Refresh the integration.
	err := service.Refresh(context.Background(), integration.ID)
	require.ErrorContains(t, err, "database write failed")

	// Assert that the failure status is persisted rather than a connected state.
	require.Equal(t, integration.ID, storage.appliedIntegrationID)
	require.Equal(t, []provider.Status{provider.StatusDisconnected}, storage.statusUpdates)
}

// A missing or unusable integration fails before discovery is attempted.
func TestServiceRefreshRejectsUnavailableIntegration(t *testing.T) {
	tests := []struct {
		name        string
		integration *models.Integration
	}{
		{name: "missing integration"},
		{
			name: "missing endpoint",
			integration: &models.Integration{
				Status: provider.StatusPending,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage := &testStorage{integration: test.integration}
			discoveryCalls := 0
			service := refresh.New(storage, func(context.Context, *models.Integration) (*catalog.Snapshot, error) {
				discoveryCalls++
				return nil, nil
			}, testStatus)
			integrationID := ulid.MakeSecure()
			if test.integration != nil {
				test.integration.ID = integrationID
			}

			err := service.Refresh(context.Background(), integrationID)

			require.ErrorContains(t, err, "integration")
			require.Zero(t, discoveryCalls)
			require.Equal(t, []provider.Status{provider.StatusDisconnected}, storage.statusUpdates)
		})
	}
}

// A discovery boundary that returns no catalog is treated as a refresh failure.
func TestServiceRefreshRejectsEmptyDiscoveryResult(t *testing.T) {
	integration := testIntegration()
	storage := &testStorage{integration: integration}
	service := refresh.New(storage, testDiscovery(nil, nil), testStatus)

	err := service.Refresh(context.Background(), integration.ID)

	require.ErrorContains(t, err, "no catalog")
	require.Equal(t, []provider.Status{provider.StatusDisconnected}, storage.statusUpdates)
}

// A status persistence failure does not hide the original refresh failure.
func TestServiceRefreshPreservesOriginalErrorWhenStatusUpdateFails(t *testing.T) {
	integration := testIntegration()
	storage := &testStorage{
		integration: integration,
		applyErr:    errors.New("database write failed"),
		statusErr:   errors.New("status write failed"),
	}
	service := refresh.New(storage, testDiscovery(&catalog.Snapshot{}, nil), testStatus)

	err := service.Refresh(context.Background(), integration.ID)

	require.ErrorContains(t, err, "database write failed")
	require.NotContains(t, err.Error(), "status write failed")
	require.Empty(t, storage.statusUpdates)
}

//=============================================================================
// Test Doubles
//=============================================================================

// testStorage records refresh calls while satisfying the MCP storage boundary.
type testStorage struct {
	integration          *models.Integration
	catalog              catalog.Snapshot
	appliedIntegrationID ulid.ULID
	appliedPlan          catalog.Plan
	applyErr             error
	statusErr            error
	statusUpdates        []provider.Status
}

//var _ store.Storage = (*testStorage)(nil)

// LoadCatalog returns the configured stored snapshot.
func (s *testStorage) LoadCatalog(context.Context, ulid.ULID) (catalog.Snapshot, error) {
	return s.catalog, nil
}

// ApplyCatalog records the plan supplied by the refresh service.
func (s *testStorage) ApplyCatalog(_ context.Context, integrationID ulid.ULID, plan catalog.Plan) error {
	s.appliedIntegrationID = integrationID
	s.appliedPlan = plan
	return s.applyErr
}

// RetrieveIntegration returns the configured integration when its ID matches.
func (s *testStorage) RetrieveIntegration(_ context.Context, id ulid.ULID) (*models.Integration, error) {
	if s.integration != nil && s.integration.ID == id {
		return s.integration, nil
	}
	return nil, nil
}

// ListIntegrations returns the single configured integration.
func (s *testStorage) ListIntegrations(context.Context) ([]*models.Integration, error) {
	return []*models.Integration{s.integration}, nil
}

// SetIntegrationAuthType accepts auth-state changes because refresh tests do
// not exercise connection bootstrap.
func (s *testStorage) SetIntegrationAuthType(context.Context, ulid.ULID, auth.Type) error {
	return nil
}

// SetIntegrationStatus records a status update requested after refresh failure.
func (s *testStorage) SetIntegrationStatus(_ context.Context, _ ulid.ULID, status provider.Status) error {
	if s.statusErr != nil {
		return s.statusErr
	}
	s.statusUpdates = append(s.statusUpdates, status)
	return nil
}

// LoadSelection returns an empty selection because these tests do not resolve tools.
func (s *testStorage) LoadSelection(context.Context, store.ScopeRef) (store.Selection, error) {
	return store.Selection{}, nil
}

// testIntegration builds an integration accepted by the refresh service.
func testIntegration() *models.Integration {
	integration := &models.Integration{
		Endpoint: sql.NullString{String: "https://mcp.example.com", Valid: true},
		Status:   provider.StatusPending,
	}
	integration.ID = ulid.MakeSecure()
	return integration
}

// Returns a fixed catalog result from the refresh discovery boundary.
func testDiscovery(snapshot *catalog.Snapshot, err error) refresh.DiscoverCatalog {
	return func(context.Context, *models.Integration) (*catalog.Snapshot, error) {
		return snapshot, err
	}
}

// testStatus maps every refresh failure to a disconnected integration status.
func testStatus(error) provider.Status {
	return provider.StatusDisconnected
}
