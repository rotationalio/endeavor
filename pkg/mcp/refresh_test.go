// Tests for [IntegrationRefreshTask.doIntegrationUpdates]: capability diff behavior,
// return value semantics for changed, and storev2 mock call counts.
package mcp

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
	"go.rtnl.ai/endeavor/pkg/mcp/compare"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// TestIntegrationRefreshTask_doIntegrationUpdates_bothNilCapabilities verifies the store
// and server snapshots have no attached tools, resources, prompts, or schemas (default nil slices).
// Capability aggregate hashes match, so changed is false and no create/update/delete MCP
// calls occur; UpdateIntegration still runs once to persist LastRefresh and related fields.
func TestIntegrationRefreshTask_doIntegrationUpdates_bothNilCapabilities(t *testing.T) {
	ctx := context.Background()
	id := ulid.MakeSecure()
	task := &IntegrationRefreshTask{IntegrationID: id}
	tx := newDoIntegrationUpdatesTestTxn(t)

	storeInteg := &models.Integration{Name: "both-nil"}
	serverInteg := &models.Integration{Name: "both-nil"}

	changed, err := task.doIntegrationUpdates(
		ctx, tx.Txn,
		storeInteg, nil, nil, nil, nil, nil,
		serverInteg, nil, nil, nil, nil, nil,
	)
	require.NoError(t, err)
	require.False(t, changed, "nil vs nil capabilities should not count as changed")

	tx.AssertCalls(t, "UpdateIntegration", 1)
	tx.AssertCalls(t, "CreateMCPTool", 0)
	tx.AssertCalls(t, "UpdateMCPTool", 0)
	tx.AssertCalls(t, "DeleteMCPTool", 0)
	tx.AssertCalls(t, "CreateMCPResource", 0)
	tx.AssertCalls(t, "UpdateMCPResource", 0)
	tx.AssertCalls(t, "DeleteMCPResource", 0)
	tx.AssertCalls(t, "CreateMCPPrompt", 0)
	tx.AssertCalls(t, "UpdateMCPPrompt", 0)
	tx.AssertCalls(t, "DeleteMCPPrompt", 0)
	tx.AssertCalls(t, "CreateSchema", 0)
	tx.AssertCalls(t, "UpdateSchema", 0)
	tx.AssertCalls(t, "DeleteSchema", 0)
}

// TestIntegrationRefreshTask_doIntegrationUpdates_storePopulatedServerNil covers the case
// where the persisted integration still lists tools, resources, prompts, and schemas but the
// server snapshot has none (nil slices). Expect deletes only—one per kind—and changed true because
// the capability root hash differs; UpdateIntegration runs once as always.
func TestIntegrationRefreshTask_doIntegrationUpdates_storePopulatedServerNil(t *testing.T) {
	ctx := context.Background()
	id := ulid.MakeSecure()
	task := &IntegrationRefreshTask{IntegrationID: id}
	tx := newDoIntegrationUpdatesTestTxn(t)

	storeInteg := &models.Integration{Name: "one-nil"}
	storeTools := []*models.MCPTool{{Name: "t1", Description: sql.NullString{String: "d", Valid: true}}}
	storeResources := []*models.MCPResource{{Name: "r1", Description: sql.NullString{String: "d", Valid: true}}}
	storePrompts := []*models.MCPPrompt{{Name: "p1", Description: sql.NullString{String: "d", Valid: true}}}
	storeInputSchemas := []*compare.ToolSchemaData{refreshTestSchema("t1", "input", `{"type":"string"}`)}
	storeOutputSchemas := []*compare.ToolSchemaData{refreshTestSchema("t1", "output", `{"type":"number"}`)}

	serverInteg := &models.Integration{Name: "one-nil"}

	changed, err := task.doIntegrationUpdates(
		ctx, tx.Txn,
		storeInteg, storeTools, storeInputSchemas, storeOutputSchemas, storeResources, storePrompts,
		serverInteg, nil, nil, nil, nil, nil,
	)
	require.NoError(t, err)
	require.True(t, changed)

	tx.AssertCalls(t, "DeleteMCPTool", 1)
	tx.AssertCalls(t, "DeleteMCPResource", 1)
	tx.AssertCalls(t, "DeleteMCPPrompt", 1)
	tx.AssertCalls(t, "UpdateIntegration", 1)
	tx.AssertCalls(t, "CreateMCPTool", 0)
	tx.AssertCalls(t, "UpdateMCPTool", 0)
	tx.AssertCalls(t, "CreateMCPResource", 0)
	tx.AssertCalls(t, "UpdateMCPResource", 0)
	tx.AssertCalls(t, "CreateMCPPrompt", 0)
	tx.AssertCalls(t, "UpdateMCPPrompt", 0)
	tx.AssertCalls(t, "CreateSchema", 0)
	tx.AssertCalls(t, "UpdateSchema", 0)
	tx.AssertCalls(t, "DeleteSchema", 2)
}

// TestIntegrationRefreshTask_doIntegrationUpdates_bothSameCapabilities asserts that when
// store and server attach the same tools, resources, prompts, and schemas (same pointers and
// thus identical hashes), changed is false and no MCP mutations run besides the mandatory
// UpdateIntegration.
func TestIntegrationRefreshTask_doIntegrationUpdates_bothSameCapabilities(t *testing.T) {
	ctx := context.Background()
	id := ulid.MakeSecure()
	task := &IntegrationRefreshTask{IntegrationID: id}
	tx := newDoIntegrationUpdatesTestTxn(t)

	tool := &models.MCPTool{Name: "alpha", Description: sql.NullString{String: "a", Valid: true}}
	res := &models.MCPResource{Name: "r1", Description: sql.NullString{String: "x", Valid: true}}
	prompt := &models.MCPPrompt{Name: "p1", Description: sql.NullString{String: "m", Valid: true}}

	storeInteg := &models.Integration{Name: "same"}
	storeTools := []*models.MCPTool{tool}
	storeResources := []*models.MCPResource{res}
	storePrompts := []*models.MCPPrompt{prompt}
	storeInputSchemas := []*compare.ToolSchemaData{refreshTestSchema("alpha", "input", `{"type":"string"}`)}
	storeOutputSchemas := []*compare.ToolSchemaData{refreshTestSchema("alpha", "output", `{"type":"number"}`)}

	serverInteg := &models.Integration{Name: "same"}
	serverTools := []*models.MCPTool{tool}
	serverResources := []*models.MCPResource{res}
	serverPrompts := []*models.MCPPrompt{prompt}
	serverInputSchemas := []*compare.ToolSchemaData{storeInputSchemas[0]}
	serverOutputSchemas := []*compare.ToolSchemaData{storeOutputSchemas[0]}

	changed, err := task.doIntegrationUpdates(
		ctx, tx.Txn,
		storeInteg, storeTools, storeInputSchemas, storeOutputSchemas, storeResources, storePrompts,
		serverInteg, serverTools, serverInputSchemas, serverOutputSchemas, serverResources, serverPrompts,
	)
	require.NoError(t, err)
	require.False(t, changed)

	tx.AssertCalls(t, "UpdateIntegration", 1)
	tx.AssertCalls(t, "CreateMCPTool", 0)
	tx.AssertCalls(t, "UpdateMCPTool", 0)
	tx.AssertCalls(t, "DeleteMCPTool", 0)
	tx.AssertCalls(t, "CreateMCPResource", 0)
	tx.AssertCalls(t, "UpdateMCPResource", 0)
	tx.AssertCalls(t, "DeleteMCPResource", 0)
	tx.AssertCalls(t, "CreateMCPPrompt", 0)
	tx.AssertCalls(t, "UpdateMCPPrompt", 0)
	tx.AssertCalls(t, "DeleteMCPPrompt", 0)
	tx.AssertCalls(t, "CreateSchema", 0)
	tx.AssertCalls(t, "UpdateSchema", 0)
	tx.AssertCalls(t, "DeleteSchema", 0)
}

// TestIntegrationRefreshTask_doIntegrationUpdates_maximalCapabilityDiff builds store vs
// server capability sets that exercise exactly one create, one update, and one delete per
// kind (tools, resources, prompts, input schemas, and output schemas), mirroring the full-ops layout in
// TestIntegrationCompare in pkg/mcp/compare. Expect changed true and three mutating calls
// per MCP type, plus UpdateIntegration.
func TestIntegrationRefreshTask_doIntegrationUpdates_maximalCapabilityDiff(t *testing.T) {
	ctx := context.Background()
	id := ulid.MakeSecure()
	task := &IntegrationRefreshTask{IntegrationID: id}
	tx := newDoIntegrationUpdatesTestTxn(t)

	noopTool := &models.MCPTool{Name: "noop", Description: sql.NullString{String: "noop", Valid: true}}
	createTool := &models.MCPTool{Name: "create", Description: sql.NullString{String: "create", Valid: true}}
	updateToolStore := &models.MCPTool{Name: "update", Description: sql.NullString{String: "store", Valid: true}}
	updateToolServer := &models.MCPTool{Name: "update", Description: sql.NullString{String: "server", Valid: true}}
	deleteTool := &models.MCPTool{Name: "delete", Description: sql.NullString{String: "delete", Valid: true}}

	noopRes := &models.MCPResource{Name: "noop", Description: sql.NullString{String: "noop", Valid: true}}
	createRes := &models.MCPResource{Name: "create", Description: sql.NullString{String: "create", Valid: true}}
	updateResStore := &models.MCPResource{Name: "update", Description: sql.NullString{String: "store", Valid: true}}
	updateResServer := &models.MCPResource{Name: "update", Description: sql.NullString{String: "server", Valid: true}}
	deleteRes := &models.MCPResource{Name: "delete", Description: sql.NullString{String: "delete", Valid: true}}

	noopPrompt := &models.MCPPrompt{Name: "noop", Description: sql.NullString{String: "noop", Valid: true}}
	createPrompt := &models.MCPPrompt{Name: "create", Description: sql.NullString{String: "create", Valid: true}}
	updatePromptStore := &models.MCPPrompt{Name: "update", Description: sql.NullString{String: "store", Valid: true}}
	updatePromptServer := &models.MCPPrompt{Name: "update", Description: sql.NullString{String: "server", Valid: true}}
	deletePrompt := &models.MCPPrompt{Name: "delete", Description: sql.NullString{String: "delete", Valid: true}}

	storeInputSchemas := []*compare.ToolSchemaData{
		refreshTestSchema("noop", "input", `{"type":"object"}`),
		refreshTestSchema("update", "input", `{"type":"string"}`),
		refreshTestSchema("delete", "input", `{"type":"number"}`),
	}
	serverInputSchemas := []*compare.ToolSchemaData{
		refreshTestSchema("noop", "input", `{"type":"object"}`),
		refreshTestSchema("update", "input", `{"type":"boolean"}`),
		refreshTestSchema("create", "input", `{"type":"array"}`),
	}
	storeOutputSchemas := []*compare.ToolSchemaData{
		refreshTestSchema("noop", "output", `{"type":"object"}`),
		refreshTestSchema("update", "output", `{"type":"string"}`),
		refreshTestSchema("delete", "output", `{"type":"number"}`),
	}
	serverOutputSchemas := []*compare.ToolSchemaData{
		refreshTestSchema("noop", "output", `{"type":"object"}`),
		refreshTestSchema("update", "output", `{"type":"boolean"}`),
		refreshTestSchema("create", "output", `{"type":"array"}`),
	}

	storeInteg := &models.Integration{Name: "max"}
	storeTools := []*models.MCPTool{noopTool, updateToolStore, deleteTool}
	storeResources := []*models.MCPResource{noopRes, updateResStore, deleteRes}
	storePrompts := []*models.MCPPrompt{noopPrompt, updatePromptStore, deletePrompt}

	serverInteg := &models.Integration{Name: "max"}
	serverTools := []*models.MCPTool{noopTool, updateToolServer, createTool}
	serverResources := []*models.MCPResource{noopRes, updateResServer, createRes}
	serverPrompts := []*models.MCPPrompt{noopPrompt, updatePromptServer, createPrompt}

	changed, err := task.doIntegrationUpdates(
		ctx, tx.Txn,
		storeInteg, storeTools, storeInputSchemas, storeOutputSchemas, storeResources, storePrompts,
		serverInteg, serverTools, serverInputSchemas, serverOutputSchemas, serverResources, serverPrompts,
	)
	require.NoError(t, err)
	require.True(t, changed)

	tx.AssertCalls(t, "CreateMCPTool", 1)
	tx.AssertCalls(t, "UpdateMCPTool", 1)
	tx.AssertCalls(t, "DeleteMCPTool", 1)
	tx.AssertCalls(t, "CreateMCPResource", 1)
	tx.AssertCalls(t, "UpdateMCPResource", 1)
	tx.AssertCalls(t, "DeleteMCPResource", 1)
	tx.AssertCalls(t, "CreateMCPPrompt", 1)
	tx.AssertCalls(t, "UpdateMCPPrompt", 1)
	tx.AssertCalls(t, "DeleteMCPPrompt", 1)
	tx.AssertCalls(t, "CreateSchema", 2)
	tx.AssertCalls(t, "UpdateSchema", 2)
	tx.AssertCalls(t, "DeleteSchema", 2)
	tx.AssertCalls(t, "UpdateIntegration", 1)
}

// TestIntegrationRefreshTask_doIntegrationUpdates_storeBeginAndTxnCalls repeats the
// both-nil capability scenario but obtains the transaction from [store.Store.Begin].
// Confirms [mock.Store.AssertCalls]
// records Begin exactly once and the txn sees the same UpdateIntegration-only pattern as
// [TestIntegrationRefreshTask_doIntegrationUpdates_bothNilCapabilities].
func TestIntegrationRefreshTask_doIntegrationUpdates_storeBeginAndTxnCalls(t *testing.T) {
	ctx := context.Background()
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	configureRefreshMock(backend)
	gotTxn, err := st.Begin(ctx, nil)
	require.NoError(t, err)
	backend.AssertCalls(t, mock.BeginTx, 1)

	task := &IntegrationRefreshTask{Store: st, IntegrationID: ulid.MakeSecure()}
	storeInteg := &models.Integration{Name: "via-store"}
	serverInteg := &models.Integration{Name: "via-store"}

	changed, err := task.doIntegrationUpdates(
		ctx, gotTxn,
		storeInteg, nil, nil, nil, nil, nil,
		serverInteg, nil, nil, nil, nil, nil,
	)
	require.NoError(t, err)
	require.False(t, changed)

	backend.AssertCalls(t, mock.BeginTx, 1)
	backend.AssertCalls(t, mock.UpdateIntegration, 1)
	backend.AssertCalls(t, mock.CreateMCPTool, 0)
	backend.AssertCalls(t, mock.UpdateMCPTool, 0)
	backend.AssertCalls(t, mock.DeleteMCPTool, 0)
	backend.AssertCalls(t, mock.CreateMCPResource, 0)
	backend.AssertCalls(t, mock.UpdateMCPResource, 0)
	backend.AssertCalls(t, mock.DeleteMCPResource, 0)
	backend.AssertCalls(t, mock.CreateMCPPrompt, 0)
	backend.AssertCalls(t, mock.UpdateMCPPrompt, 0)
	backend.AssertCalls(t, mock.DeleteMCPPrompt, 0)
	backend.AssertCalls(t, mock.CreateSchema, 0)
	backend.AssertCalls(t, mock.UpdateSchema, 0)
	backend.AssertCalls(t, mock.DeleteSchema, 0)
}

// TestShouldQueueIntegrationRefresh verifies periodic and startup refresh scheduling rules.
// Cases are grouped into six sections: startup vs periodic, each with fresh, stale, or no
// last refresh. Every [enum.ClientStatus] is spelled out in each section.
func TestShouldQueueIntegrationRefresh(t *testing.T) {
	const interval = time.Hour
	now := time.Now()
	fresh := fields.Time(now)
	stale := fields.Time(now.Add(-2 * interval))
	none := fields.Timestamp{}

	type statusCase struct {
		status   clienttype.Status
		label    string
		expected bool
	}

	sections := []struct {
		name    string
		last    fields.Timestamp
		startup bool
		cases   []statusCase
	}{
		{
			name:    "startup_fresh",
			last:    fresh,
			startup: true,
			cases: []statusCase{
				{clienttype.StatusUnknown, "unknown", true},
				{clienttype.StatusPending, "pending", true},
				{clienttype.StatusDisabled, "disabled", false}, // only false for disabled
				{clienttype.StatusDisconnected, "disconnected", true},
				{clienttype.StatusInitializing, "initializing", true},
				{clienttype.StatusConnected, "connected", true},
				{clienttype.StatusError, "error", true},
				{clienttype.StatusAuthRequired, "auth_required", true},
				{clienttype.StatusRegRequired, "reg_required", true},
			},
		},
		{
			name:    "startup_stale",
			last:    stale,
			startup: true,
			cases: []statusCase{
				{clienttype.StatusUnknown, "unknown", true},
				{clienttype.StatusPending, "pending", true},
				{clienttype.StatusDisabled, "disabled", false}, // only false for disabled
				{clienttype.StatusDisconnected, "disconnected", true},
				{clienttype.StatusInitializing, "initializing", true},
				{clienttype.StatusConnected, "connected", true},
				{clienttype.StatusError, "error", true},
				{clienttype.StatusAuthRequired, "auth_required", true},
				{clienttype.StatusRegRequired, "reg_required", true},
			},
		},
		{
			name:    "startup_none",
			last:    none,
			startup: true,
			cases: []statusCase{
				{clienttype.StatusUnknown, "unknown", true},
				{clienttype.StatusPending, "pending", true},
				{clienttype.StatusDisabled, "disabled", false}, // only false for disabled
				{clienttype.StatusDisconnected, "disconnected", true},
				{clienttype.StatusInitializing, "initializing", true},
				{clienttype.StatusConnected, "connected", true},
				{clienttype.StatusError, "error", true},
				{clienttype.StatusAuthRequired, "auth_required", true},
				{clienttype.StatusRegRequired, "reg_required", true},
			},
		},
		{
			name:    "periodic_fresh",
			last:    fresh,
			startup: false,
			cases: []statusCase{
				// always queue unknown, pending, disconnected
				{clienttype.StatusUnknown, "unknown", true},
				{clienttype.StatusPending, "pending", true},
				{clienttype.StatusDisabled, "disabled", false},
				{clienttype.StatusDisconnected, "disconnected", true},
				{clienttype.StatusInitializing, "initializing", false},
				{clienttype.StatusConnected, "connected", false},
				{clienttype.StatusError, "error", false},
				{clienttype.StatusAuthRequired, "auth_required", false},
				{clienttype.StatusRegRequired, "reg_required", false},
			},
		},
		{
			name:    "periodic_stale",
			last:    stale,
			startup: false,
			cases: []statusCase{
				// never queue disabled, error, auth_required, reg_required
				{clienttype.StatusUnknown, "unknown", true},
				{clienttype.StatusPending, "pending", true},
				{clienttype.StatusDisabled, "disabled", false},
				{clienttype.StatusDisconnected, "disconnected", true},
				{clienttype.StatusInitializing, "initializing", true},
				{clienttype.StatusConnected, "connected", true},
				{clienttype.StatusError, "error", false},
				{clienttype.StatusAuthRequired, "auth_required", false},
				{clienttype.StatusRegRequired, "reg_required", false},
			},
		},
		{
			name:    "periodic_none",
			last:    none,
			startup: false,
			cases: []statusCase{
				// never queue disabled, error, auth_required, reg_required
				{clienttype.StatusUnknown, "unknown", true},
				{clienttype.StatusPending, "pending", true},
				{clienttype.StatusDisabled, "disabled", false},
				{clienttype.StatusDisconnected, "disconnected", true},
				{clienttype.StatusInitializing, "initializing", true},
				{clienttype.StatusConnected, "connected", true},
				{clienttype.StatusError, "error", false},
				{clienttype.StatusAuthRequired, "auth_required", false},
				{clienttype.StatusRegRequired, "reg_required", false},
			},
		},
	}

	for _, sec := range sections {
		t.Run(sec.name, func(t *testing.T) {
			for _, sc := range sec.cases {
				t.Run(sc.label, func(t *testing.T) {
					integ := &models.Integration{Status: sc.status, LastRefresh: sec.last}
					require.Equal(t, sc.expected, shouldQueueIntegrationRefresh(integ, interval, sec.startup))
				})
			}
		})
	}
}

// ############################################################################
// Test helpers
// ############################################################################

// refreshTestTxn combines a storev2 transaction with its mock backend so tests
// can execute production transaction methods and assert backend call counts.
type refreshTestTxn struct {
	*store.Txn
	*mock.Store
}

// newDoIntegrationUpdatesTestTxn returns a storev2 transaction with no-op
// callbacks for every MCP tool/resource/prompt mutator plus integration updates, so
// [IntegrationRefreshTask.doIntegrationUpdates] can run without panicking when a path
// is exercised; tests assert how often each method was called via the mock backend.
func newDoIntegrationUpdatesTestTxn(t *testing.T) *refreshTestTxn {
	t.Helper()
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	configureRefreshMock(backend)

	txn, err := st.Begin(context.Background(), nil)
	require.NoError(t, err)
	return &refreshTestTxn{Txn: txn, Store: backend}
}

func configureRefreshMock(backend *mock.Store) {
	backend.OnUpdateIntegration = func(*models.Integration) error { return nil }
	backend.OnCreateMCPTool = func(*models.MCPTool) (sql.Result, error) { return nil, nil }
	backend.OnUpdateMCPTool = func(*models.MCPTool) error { return nil }
	backend.OnDeleteMCPTool = func(ulid.ULID) (sql.Result, error) { return nil, nil }
	backend.OnCreateMCPResource = func(*models.MCPResource) (sql.Result, error) { return nil, nil }
	backend.OnUpdateMCPResource = func(*models.MCPResource) error { return nil }
	backend.OnDeleteMCPResource = func(ulid.ULID) (sql.Result, error) { return nil, nil }
	backend.OnCreateMCPPrompt = func(*models.MCPPrompt) (sql.Result, error) { return nil, nil }
	backend.OnUpdateMCPPrompt = func(*models.MCPPrompt) error { return nil }
	backend.OnDeleteMCPPrompt = func(ulid.ULID) (sql.Result, error) { return nil, nil }
	backend.OnCreateSchema = func(*models.Schema) (sql.Result, error) { return nil, nil }
	backend.OnUpdateSchema = func(*models.Schema) error { return nil }
	backend.OnDeleteSchema = func(sql.NamedArg) (sql.Result, error) { return nil, nil }
}

func refreshTestSchema(toolName, kind, data string) *compare.ToolSchemaData {
	return &compare.ToolSchemaData{
		ToolName: toolName,
		Schema: &models.Schema{
			BaseModel: tidal.BaseModel{ID: ulid.MakeSecure()},
			Name:      toolName + " " + kind + " schema",
			Slug:      "mcp-" + toolName + "-" + kind + "-schema",
			MimeType:  "application/schema+json",
			Version:   "draft-07",
			Data:      sql.NullString{String: data, Valid: true},
		},
	}
}
