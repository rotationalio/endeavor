package store_test

import (
	"encoding/json"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/mcp/adapter"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// MCP Catalog Adapter
//=============================================================================

// A catalog plan stores integration discovery metadata and every supported
// capability type in one adapter call.
func (s *storeSuite) TestMCPCatalogAdapterAppliesCompleteCatalog() {
	// Set up an integration that owns the discovered catalog.
	ctx := s.Context()
	integration := suite.NewIntegration()
	integration.AuthType = auth.TypeUnknown
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	repository := adapter.New(s.Store)
	discovered := testCatalogSnapshot()

	// Apply the initial server catalog through the MCP persistence boundary.
	plan, err := catalog.BuildPlan(catalog.Snapshot{}, discovered)
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	// Assert that the integration and all capability records were persisted.
	stored, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), stored.Tools, 1)
	require.Len(s.T(), stored.Resources, 1)
	require.Len(s.T(), stored.Prompts, 1)
	require.False(s.T(), stored.Tools[0].State.ID.IsZero())
	require.JSONEq(s.T(), string(discovered.Tools[0].InputSchema), string(stored.Tools[0].InputSchema))
	require.Equal(s.T(), discovered.Resources[0].URI, stored.Resources[0].URI)
	require.Equal(s.T(), discovered.Prompts[0].Name, stored.Prompts[0].Name)

	updated, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), provider.StatusConnected, updated.Status)
	require.Equal(s.T(), auth.TypeNone, updated.AuthType)
	require.Equal(s.T(), discovered.Integration.ProtocolVersion, updated.ProtocolVersion.String)
	require.False(s.T(), updated.LastRefresh.IsZero())
}

// OAuth bootstrap records its selected auth type separately from the existing
// status transition owned by the refresh service.
func (s *storeSuite) TestMCPCatalogAdapterSetsIntegrationAuthType() {
	// Set up an integration before an OAuth challenge has classified it.
	ctx := s.Context()
	integration := suite.NewIntegration()
	integration.AuthType = auth.TypeUnknown
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	repository := adapter.New(s.Store)

	// Persist the mechanism selected by an OAuth bootstrap attempt.
	require.NoError(s.T(), repository.SetIntegrationAuthType(ctx, integration.ID, auth.TypeOAuth2Token))

	// Assert that no status transition was coupled to the auth-type update.
	updated, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), auth.TypeOAuth2Token, updated.AuthType)
	require.Equal(s.T(), provider.StatusPending, updated.Status)
}

// A changed tool replaces its schemas while missing unreferenced capabilities
// are removed from the stored catalog.
func (s *storeSuite) TestMCPCatalogAdapterUpdatesAndDeletesCapabilities() {
	// Set up an integration with a persisted catalog.
	ctx := s.Context()
	integration := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	repository := adapter.New(s.Store)
	initial := testCatalogSnapshot()
	initialPlan, err := catalog.BuildPlan(catalog.Snapshot{}, initial)
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, initialPlan))

	// Discover a changed tool while resources and prompts are no longer advertised.
	stored, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	changed := testCatalogSnapshot()
	changed.Tools[0].Description = "Updated tool description."
	changed.Tools[0].InputSchema = json.RawMessage(`{"type":"object","required":["value"]}`)
	changed.Resources = nil
	changed.Prompts = nil
	plan, err := catalog.BuildPlan(stored, changed)
	require.NoError(s.T(), err)

	// Apply the reconciliation plan.
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	// Assert that the changed tool remains active and omitted capabilities are gone.
	refreshed, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), refreshed.Tools, 1)
	require.Equal(s.T(), "Updated tool description.", refreshed.Tools[0].Description)
	require.JSONEq(s.T(), `{"type":"object","required":["value"]}`, string(refreshed.Tools[0].InputSchema))
	require.Empty(s.T(), refreshed.Resources)
	require.Empty(s.T(), refreshed.Prompts)
}

// Tool schema updates reuse the existing rows, remove stale schemas when a
// schema disappears, and delete the remaining schemas with the tool.
func (s *storeSuite) TestMCPCatalogAdapterSynchronizesAndRemovesToolSchemas() {
	// Create an integration and persist a complete catalog so the test starts
	// with one tool and both of its schema rows.
	ctx := s.Context()
	integration := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	repository := adapter.New(s.Store)

	initial := testCatalogSnapshot()
	plan, err := catalog.BuildPlan(catalog.Snapshot{}, initial)
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	// The catalog view exposes schema JSON, while the store model exposes the
	// schema row IDs needed to verify persistence and cleanup.
	stored, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), stored.Tools, 1)
	require.NotNil(s.T(), stored.Tools[0].InputSchema)
	require.NotNil(s.T(), stored.Tools[0].OutputSchema)
	toolID := stored.Tools[0].State.ID
	modelTool, err := s.Store.RetrieveMCPTool(ctx, toolID)
	require.NoError(s.T(), err)
	inputID := modelTool.InputSchemaID.ULID
	outputID := modelTool.OutputSchemaID.ULID

	// Change both schemas and verify each row is updated in place.
	changed := testCatalogSnapshot()
	changed.Tools[0].InputSchema = json.RawMessage(`{"type":"object","required":["value"]}`)
	changed.Tools[0].OutputSchema = json.RawMessage(`{"type":"object","required":["result"]}`)
	stored, err = repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	// Build from the stored snapshot so the adapter treats this as an update,
	// rather than as a new tool.
	plan, err = catalog.BuildPlan(stored, changed)
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	// The tool keeps its identity and schema rows while their stored JSON
	// content is synchronized with the newly discovered catalog.
	synced, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), toolID, synced.Tools[0].State.ID)
	require.NotNil(s.T(), synced.Tools[0].InputSchema)
	require.NotNil(s.T(), synced.Tools[0].OutputSchema)
	syncedModelTool, err := s.Store.RetrieveMCPTool(ctx, toolID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), inputID, syncedModelTool.InputSchemaID.ULID)
	require.Equal(s.T(), outputID, syncedModelTool.OutputSchemaID.ULID)
	require.JSONEq(s.T(), string(changed.Tools[0].InputSchema), syncedModelTool.InputSchema.Data.String)
	require.JSONEq(s.T(), string(changed.Tools[0].OutputSchema), syncedModelTool.OutputSchema.Data.String)

	// Remove the output schema and verify only that stale row is deleted.
	withoutOutput := changed
	withoutOutput.Tools[0].OutputSchema = nil
	stored, err = repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	// Reconcile the catalog again with the output schema omitted.
	plan, err = catalog.BuildPlan(stored, withoutOutput)
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	withoutOutputStored, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Empty(s.T(), withoutOutputStored.Tools[0].OutputSchema)
	require.NotNil(s.T(), withoutOutputStored.Tools[0].InputSchema)
	withoutOutputModelTool, err := s.Store.RetrieveMCPTool(ctx, toolID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), inputID, withoutOutputModelTool.InputSchemaID.ULID)
	require.False(s.T(), withoutOutputModelTool.OutputSchemaID.Valid)
	_, err = s.Store.RetrieveSchema(ctx, outputID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
	_, err = s.Store.RetrieveSchema(ctx, inputID)
	require.NoError(s.T(), err)

	// Remove the unselected tool and verify its last schema is deleted too.
	stored, err = repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	// An unreferenced missing tool is eligible for deletion rather than
	// deprecation, so this plan should remove the tool and its final schema.
	plan, err = catalog.BuildPlan(stored, catalog.Snapshot{Integration: withoutOutput.Integration})
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	// No tool or schema row remains after the tool is deleted.
	final, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Empty(s.T(), final.Tools)
	_, err = s.Store.RetrieveSchema(ctx, inputID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// Missing capabilities that remain selected by an experiment are preserved as
// deprecated instead of being deleted, regardless of their capability type.
func (s *storeSuite) TestMCPCatalogAdapterDeprecatesReferencedCapabilities() {
	// Set up an integration and persist one advertised capability of each type.
	ctx := s.Context()
	integration := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	repository := adapter.New(s.Store)
	initial := testCatalogSnapshot()
	initialPlan, err := catalog.BuildPlan(catalog.Snapshot{}, initial)
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, initialPlan))

	// Associate each stored capability with an existing experiment before it disappears.
	stored, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), stored.Tools, 1)
	require.Len(s.T(), stored.Resources, 1)
	require.Len(s.T(), stored.Prompts, 1)
	require.NoError(s.T(), s.Store.CreateExperimentTool(ctx, &models.ExperimentTool{
		ExperimentID: suite.ExperimentID,
		ToolID:       stored.Tools[0].State.ID,
	}))
	require.NoError(s.T(), s.Store.CreateExperimentResource(ctx, &models.ExperimentResource{
		ExperimentID: suite.ExperimentID,
		ResourceID:   stored.Resources[0].State.ID,
	}))
	require.NoError(s.T(), s.Store.CreateExperimentPrompt(ctx, &models.ExperimentPrompt{
		ExperimentID: suite.ExperimentID,
		PromptID:     stored.Prompts[0].State.ID,
	}))

	// Reload the stored catalog so its selection state is part of the plan.
	stored, err = repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)

	// Reconcile an empty server catalog.
	plan, err := catalog.BuildPlan(stored, catalog.Snapshot{
		Integration: initial.Integration,
	})
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	// Assert that the selected historical capabilities remain stored but unavailable.
	refreshed, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), refreshed.Tools, 1)
	require.Len(s.T(), refreshed.Resources, 1)
	require.Len(s.T(), refreshed.Prompts, 1)
	require.True(s.T(), refreshed.Tools[0].State.Deprecated)
	require.True(s.T(), refreshed.Resources[0].State.Deprecated)
	require.True(s.T(), refreshed.Prompts[0].State.Deprecated)
}

// A previously deprecated tool is revived in storage with its identity and
// schemas intact when the server advertises it again.
func (s *storeSuite) TestMCPCatalogAdapterRevivesDeprecatedTool() {
	// Persist a complete catalog first; the later disappearance will then
	// exercise the selected-tool deprecation path.
	ctx := s.Context()
	integration := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	repository := adapter.New(s.Store)

	initial := testCatalogSnapshot()
	plan, err := catalog.BuildPlan(catalog.Snapshot{}, initial)
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	stored, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	toolID := stored.Tools[0].State.ID
	// Capture the persisted schema IDs so revival can prove it reuses the
	// original rows instead of creating duplicates.
	modelTool, err := s.Store.RetrieveMCPTool(ctx, toolID)
	require.NoError(s.T(), err)
	inputID := modelTool.InputSchemaID.ULID
	outputID := modelTool.OutputSchemaID.ULID
	// Selecting the tool makes it eligible for deprecation, not deletion, when
	// the server stops advertising it.
	require.NoError(s.T(), s.Store.CreateExperimentTool(ctx, &models.ExperimentTool{
		ExperimentID: suite.ExperimentID,
		ToolID:       toolID,
	}))

	// Remove the selected tool so the adapter marks it deprecated.
	stored, err = repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	plan, err = catalog.BuildPlan(stored, catalog.Snapshot{
		Integration: initial.Integration,
	})
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	// Confirm the missing selected tool remains persisted but is unavailable.
	deprecated, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), deprecated.Tools, 1)
	require.True(s.T(), deprecated.Tools[0].State.Deprecated)

	// Advertise the same tool again and apply the revival plan.
	stored, err = repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	plan, err = catalog.BuildPlan(stored, initial)
	require.NoError(s.T(), err)
	// The planner should classify the returning tool as a revival.
	require.Len(s.T(), plan.Tools.Revive, 1)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))

	// Revival clears deprecation while preserving both capability and schema
	// identities.
	revived, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Len(s.T(), revived.Tools, 1)
	require.Equal(s.T(), toolID, revived.Tools[0].State.ID)
	require.False(s.T(), revived.Tools[0].State.Deprecated)
	require.NotNil(s.T(), revived.Tools[0].InputSchema)
	require.NotNil(s.T(), revived.Tools[0].OutputSchema)
	revivedModelTool, err := s.Store.RetrieveMCPTool(ctx, toolID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), inputID, revivedModelTool.InputSchemaID.ULID)
	require.Equal(s.T(), outputID, revivedModelTool.OutputSchemaID.ULID)
}

// An invalid integration catalog is rejected before persistence begins.
func (s *storeSuite) TestMCPCatalogAdapterRejectsInvalidCatalogBeforePersistence() {
	// Set up an integration and a catalog whose metadata is invalid JSON.
	ctx := s.Context()
	integration := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	repository := adapter.New(s.Store)
	discovered := testCatalogSnapshot()
	discovered.Integration.Metadata = json.RawMessage(`{`)

	// BuildPlan should reject the malformed discovery before a write plan exists.
	_, err := catalog.BuildPlan(catalog.Snapshot{}, discovered)
	require.ErrorContains(s.T(), err, "integration metadata")

	// Confirm that rejecting the plan left the integration catalog untouched.
	stored, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Empty(s.T(), stored.Tools)
	require.Empty(s.T(), stored.Resources)
	require.Empty(s.T(), stored.Prompts)
}

// A selected experiment scope loads all capability types, schema associations,
// and the integrations that own the selection.
func (s *storeSuite) TestMCPCatalogAdapterLoadsCompleteSelection() {
	// Set up an integration with a persisted complete catalog.
	ctx := s.Context()
	integration := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	repository := adapter.New(s.Store)
	initial := testCatalogSnapshot()
	plan, err := catalog.BuildPlan(catalog.Snapshot{}, initial)
	require.NoError(s.T(), err)
	require.NoError(s.T(), repository.ApplyCatalog(ctx, integration.ID, plan))
	stored, err := repository.LoadCatalog(ctx, integration.ID)
	require.NoError(s.T(), err)

	// Select every capability type for the experiment.
	require.NoError(s.T(), s.Store.CreateExperimentTool(ctx, &models.ExperimentTool{
		ExperimentID: suite.ExperimentID,
		ToolID:       stored.Tools[0].State.ID,
	}))
	require.NoError(s.T(), s.Store.CreateExperimentResource(ctx, &models.ExperimentResource{
		ExperimentID: suite.ExperimentID,
		ResourceID:   stored.Resources[0].State.ID,
	}))
	require.NoError(s.T(), s.Store.CreateExperimentPrompt(ctx, &models.ExperimentPrompt{
		ExperimentID: suite.ExperimentID,
		PromptID:     stored.Prompts[0].State.ID,
	}))

	// Create a new release that copies the experiment's capabilities.
	release := suite.NewRelease()
	require.NoError(s.T(), s.Store.CreateRelease(ctx, release))

	// Load the persisted capability selection.
	selection, err := repository.LoadSelection(ctx, store.ScopeRef{
		ExperimentID: ulid.NullULID{ULID: suite.ExperimentID, Valid: true},
	})
	require.NoError(s.T(), err)

	// Assert that all selected records and their integration context are available.
	require.Len(s.T(), selection.Tools, 1)
	require.NotNil(s.T(), selection.Tools[0].InputSchema)
	require.Equal(s.T(), `{"type":"object"}`, selection.Tools[0].InputSchema.Data.String)
	require.Len(s.T(), selection.Resources, 1)
	require.Len(s.T(), selection.Prompts, 1)
	require.Len(s.T(), selection.Integrations, 1)
	require.Equal(s.T(), integration.ID, selection.Integrations[0].ID)

	// Load the release's independent snapshot of the same selected capabilities.
	releaseSelection, err := repository.LoadSelection(ctx, store.ScopeRef{
		ReleaseID: ulid.NullULID{ULID: release.ID, Valid: true},
	})
	require.NoError(s.T(), err)

	// Assert that release selection follows the same capability-loading path.
	require.Len(s.T(), releaseSelection.Tools, 1)
	require.Len(s.T(), releaseSelection.Resources, 1)
	require.Len(s.T(), releaseSelection.Prompts, 1)
	require.Len(s.T(), releaseSelection.Integrations, 1)
	require.Equal(s.T(), integration.ID, releaseSelection.Integrations[0].ID)

	// Load selected tool records and perform usage accounting through the
	// runtime adapter.
	runtime := adapter.New(s.Store)
	selectedIDs, err := runtime.ExperimentTools(ctx, suite.ExperimentID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), []mcp.ToolID{stored.Tools[0].State.ID}, selectedIDs)
	records, err := runtime.LoadTools(ctx, selectedIDs)
	require.NoError(s.T(), err)
	require.Len(s.T(), records, 1)
	require.Equal(s.T(), integration.Name, records[0].Tool.ServerName)
	require.Equal(s.T(), `{"type":"object"}`, string(records[0].Tool.InputSchema))
	releaseIDs, err := runtime.ReleaseTools(ctx, release.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), selectedIDs, releaseIDs)

	require.NoError(s.T(), runtime.RecordToolUsage(ctx, []mcp.ToolUsage{{
		ServerID:    integration.ID,
		Invocations: 2,
		Errors:      1,
		Latencies:   []time.Duration{time.Millisecond},
	}}))
	updatedIntegration, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), updatedIntegration.UsageID.Valid)
	integrationUsage, err := s.Store.RetrieveUsage(ctx, updatedIntegration.UsageID.ULID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), uint64(2), integrationUsage.Invocations)
	require.Equal(s.T(), uint64(1), integrationUsage.Errors)
	require.Equal(s.T(), time.Millisecond, integrationUsage.Latency.Total())

	// Load the same records through an explicit task capability scope. This
	// bypasses experiment/release association tables but must preserve the
	// complete capability and integration loading path.
	taskSelection, err := repository.LoadSelection(ctx, store.ScopeRef{
		Capabilities: &store.CapabilityIDs{
			Tools:     []ulid.ULID{stored.Tools[0].State.ID},
			Resources: []ulid.ULID{stored.Resources[0].State.ID},
			Prompts:   []ulid.ULID{stored.Prompts[0].State.ID},
		},
	})
	require.NoError(s.T(), err)
	require.Len(s.T(), taskSelection.Tools, 1)
	require.Len(s.T(), taskSelection.Resources, 1)
	require.Len(s.T(), taskSelection.Prompts, 1)
	require.Len(s.T(), taskSelection.Integrations, 1)
	require.Equal(s.T(), integration.ID, taskSelection.Integrations[0].ID)
}

// A capability lookup rejects an ambiguous scope before it accesses persistence.
func (s *storeSuite) TestMCPCatalogAdapterRejectsAmbiguousSelectionScope() {
	// Set up the MCP adapter over the suite store.
	repository := adapter.New(s.Store)

	// Request both available scope types.
	_, err := repository.LoadSelection(s.Context(), store.ScopeRef{
		ExperimentID: ulid.NullULID{ULID: suite.ExperimentID, Valid: true},
		ReleaseID:    ulid.NullULID{ULID: suite.ReleaseID, Valid: true},
	})

	// Assert that the request is rejected consistently at the persistence boundary.
	require.ErrorContains(s.T(), err, "exactly one selection scope")
}

//=============================================================================
// Test Catalog
//=============================================================================

// testCatalogSnapshot builds a complete remote catalog used by adapter tests.
func testCatalogSnapshot() catalog.Snapshot {
	return catalog.Snapshot{
		Integration: catalog.Integration{
			ProtocolVersion: "2026-07-28",
			Metadata:        json.RawMessage(`{"source":"test"}`),
			ServerInfo:      json.RawMessage(`{"name":"test-server","version":"1.0.0"}`),
			Capabilities: &catalog.ServerCapabilities{
				Tools:     &catalog.ToolCapabilities{},
				Resources: &catalog.ResourceCapabilities{},
				Prompts:   &catalog.PromptCapabilities{},
			},
			Instructions: "Use the test catalog.",
		},
		Tools: []catalog.Tool{{
			Name:         "calculate",
			Title:        "Calculate",
			Description:  "Calculate a value.",
			InputSchema:  json.RawMessage(`{"type":"object"}`),
			OutputSchema: json.RawMessage(`{"type":"object"}`),
		}},
		Resources: []catalog.Resource{{
			URI:         "resource://readme",
			Name:        "README",
			Description: "Service documentation.",
			MimeType:    "text/markdown",
		}},
		Prompts: []catalog.Prompt{{
			Name:        "summarize",
			Description: "Summarize supplied text.",
			Arguments: []catalog.PromptArgument{{
				Name:     "text",
				Required: true,
			}},
		}},
	}
}
