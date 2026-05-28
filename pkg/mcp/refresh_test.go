// Tests for [IntegrationRefreshTask.doIntegrationUpdates]: capability diff behavior,
// return value semantics for changed, and [mock.Tx] / [mock.Store] call counts.
package mcp

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

// TestIntegrationRefreshTask_doIntegrationUpdates_bothNilCapabilities verifies the store
// and server snapshots have no attached tools, resources, or prompts (default nil slices).
// Capability aggregate hashes match, so changed is false and no create/update/delete MCP
// calls occur; UpdateIntegration still runs once to persist LastRefresh and related fields.
func TestIntegrationRefreshTask_doIntegrationUpdates_bothNilCapabilities(t *testing.T) {
	ctx := context.Background()
	id := ulid.MakeSecure()
	task := &IntegrationRefreshTask{IntegrationID: id}
	tx := newDoIntegrationUpdatesTestTxn(t)

	storeInteg := &models.Integration{Name: "both-nil"}
	serverInteg := &models.Integration{Name: "both-nil"}

	changed, err := task.doIntegrationUpdates(ctx, tx, storeInteg, serverInteg)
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
}

// TestIntegrationRefreshTask_doIntegrationUpdates_storePopulatedServerNil covers the case
// where the persisted integration still lists tools, resources, and prompts but the server
// snapshot has none (nil slices). Expect deletes only—one per kind—and changed true because
// the capability root hash differs; UpdateIntegration runs once as always.
func TestIntegrationRefreshTask_doIntegrationUpdates_storePopulatedServerNil(t *testing.T) {
	ctx := context.Background()
	id := ulid.MakeSecure()
	task := &IntegrationRefreshTask{IntegrationID: id}
	tx := newDoIntegrationUpdatesTestTxn(t)

	storeInteg := &models.Integration{Name: "one-nil"}
	storeInteg.SetTools([]*models.MCPTool{{Name: "t1", Description: "d"}})
	storeInteg.SetResources([]*models.MCPResource{{Name: "r1", Description: "d"}})
	storeInteg.SetPrompts([]*models.MCPPrompt{{Name: "p1", Description: "d"}})

	serverInteg := &models.Integration{Name: "one-nil"}
	serverInteg.SetTools(nil)
	serverInteg.SetResources(nil)
	serverInteg.SetPrompts(nil)

	changed, err := task.doIntegrationUpdates(ctx, tx, storeInteg, serverInteg)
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
}

// TestIntegrationRefreshTask_doIntegrationUpdates_bothSameCapabilities asserts that when
// store and server attach the same tools, resources, and prompts (same pointers and thus
// identical hashes), changed is false and no MCP mutations run besides the mandatory
// UpdateIntegration.
func TestIntegrationRefreshTask_doIntegrationUpdates_bothSameCapabilities(t *testing.T) {
	ctx := context.Background()
	id := ulid.MakeSecure()
	task := &IntegrationRefreshTask{IntegrationID: id}
	tx := newDoIntegrationUpdatesTestTxn(t)

	tool := &models.MCPTool{Name: "alpha", Description: "a"}
	res := &models.MCPResource{Name: "r1", Description: "x"}
	prompt := &models.MCPPrompt{Name: "p1", Description: "m"}

	storeInteg := &models.Integration{Name: "same"}
	storeInteg.SetTools([]*models.MCPTool{tool})
	storeInteg.SetResources([]*models.MCPResource{res})
	storeInteg.SetPrompts([]*models.MCPPrompt{prompt})

	serverInteg := &models.Integration{Name: "same"}
	serverInteg.SetTools([]*models.MCPTool{tool})
	serverInteg.SetResources([]*models.MCPResource{res})
	serverInteg.SetPrompts([]*models.MCPPrompt{prompt})

	changed, err := task.doIntegrationUpdates(ctx, tx, storeInteg, serverInteg)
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
}

// TestIntegrationRefreshTask_doIntegrationUpdates_maximalCapabilityDiff builds store vs
// server capability sets that exercise exactly one create, one update, and one delete per
// kind (tools, resources, prompts), mirroring the full-ops layout in
// TestIntegrationCompare in pkg/mcp/compare. Expect changed true and three mutating calls
// per MCP type, plus UpdateIntegration.
func TestIntegrationRefreshTask_doIntegrationUpdates_maximalCapabilityDiff(t *testing.T) {
	ctx := context.Background()
	id := ulid.MakeSecure()
	task := &IntegrationRefreshTask{IntegrationID: id}
	tx := newDoIntegrationUpdatesTestTxn(t)

	noopTool := &models.MCPTool{Name: "noop", Description: "noop"}
	createTool := &models.MCPTool{Name: "create", Description: "create"}
	updateToolStore := &models.MCPTool{Name: "update", Description: "store"}
	updateToolServer := &models.MCPTool{Name: "update", Description: "server"}
	deleteTool := &models.MCPTool{Name: "delete", Description: "delete"}

	noopRes := &models.MCPResource{Name: "noop", Description: "noop"}
	createRes := &models.MCPResource{Name: "create", Description: "create"}
	updateResStore := &models.MCPResource{Name: "update", Description: "store"}
	updateResServer := &models.MCPResource{Name: "update", Description: "server"}
	deleteRes := &models.MCPResource{Name: "delete", Description: "delete"}

	noopPrompt := &models.MCPPrompt{Name: "noop", Description: "noop"}
	createPrompt := &models.MCPPrompt{Name: "create", Description: "create"}
	updatePromptStore := &models.MCPPrompt{Name: "update", Description: "store"}
	updatePromptServer := &models.MCPPrompt{Name: "update", Description: "server"}
	deletePrompt := &models.MCPPrompt{Name: "delete", Description: "delete"}

	storeInteg := &models.Integration{Name: "max"}
	storeInteg.SetTools([]*models.MCPTool{noopTool, updateToolStore, deleteTool})
	storeInteg.SetResources([]*models.MCPResource{noopRes, updateResStore, deleteRes})
	storeInteg.SetPrompts([]*models.MCPPrompt{noopPrompt, updatePromptStore, deletePrompt})

	serverInteg := &models.Integration{Name: "max"}
	serverInteg.SetTools([]*models.MCPTool{noopTool, updateToolServer, createTool})
	serverInteg.SetResources([]*models.MCPResource{noopRes, updateResServer, createRes})
	serverInteg.SetPrompts([]*models.MCPPrompt{noopPrompt, updatePromptServer, createPrompt})

	changed, err := task.doIntegrationUpdates(ctx, tx, storeInteg, serverInteg)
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
	tx.AssertCalls(t, "UpdateIntegration", 1)
}

// TestIntegrationRefreshTask_doIntegrationUpdates_storeBeginAndTxnCalls repeats the
// both-nil capability scenario but obtains the transaction from [mock.Store.Begin] with
// [mock.Store.OnBegin] returning a shared [mock.Tx]. Confirms [mock.Store.AssertCalls]
// records Begin exactly once and the txn sees the same UpdateIntegration-only pattern as
// [TestIntegrationRefreshTask_doIntegrationUpdates_bothNilCapabilities].
func TestIntegrationRefreshTask_doIntegrationUpdates_storeBeginAndTxnCalls(t *testing.T) {
	ctx := context.Background()
	st, err := mock.Open(nil)
	require.NoError(t, err)

	tx := newDoIntegrationUpdatesTestTxn(t)
	st.PatchCallbacks(func(m *mock.Store) {
		m.OnBegin = func(_ context.Context, opts *sql.TxOptions) (txn.Txn, error) {
			_ = opts
			return tx, nil
		}
	})

	gotTxn, err := st.Begin(ctx, store.WriteOpts)
	require.NoError(t, err)
	st.AssertCalls(t, mock.Begin, 1)

	task := &IntegrationRefreshTask{Store: st, IntegrationID: ulid.MakeSecure()}
	storeInteg := &models.Integration{Name: "via-store"}
	serverInteg := &models.Integration{Name: "via-store"}

	changed, err := task.doIntegrationUpdates(ctx, gotTxn, storeInteg, serverInteg)
	require.NoError(t, err)
	require.False(t, changed)

	st.AssertCalls(t, mock.Begin, 1)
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
}

// TestShouldQueueIntegrationRefresh verifies periodic and startup refresh scheduling rules.
// Cases are grouped into six sections: startup vs periodic, each with fresh, stale, or no
// last refresh. Every [enum.IntegrationStatus] is spelled out in each section.
func TestShouldQueueIntegrationRefresh(t *testing.T) {
	const interval = time.Hour
	now := time.Now()
	fresh := sql.NullTime{Valid: true, Time: now}
	stale := sql.NullTime{Valid: true, Time: now.Add(-2 * interval)}
	none := sql.NullTime{}

	type statusCase struct {
		status   enum.IntegrationStatus
		label    string
		expected bool
	}

	sections := []struct {
		name    string
		last    sql.NullTime
		startup bool
		cases   []statusCase
	}{
		{
			name:    "startup_fresh",
			last:    fresh,
			startup: true,
			cases: []statusCase{
				{enum.IntegrationStatusUnknown, "unknown", true},
				{enum.IntegrationStatusPending, "pending", true},
				{enum.IntegrationStatusDisabled, "disabled", false}, // only false for disabled
				{enum.IntegrationStatusDisconnected, "disconnected", true},
				{enum.IntegrationStatusInitializing, "initializing", true},
				{enum.IntegrationStatusConnected, "connected", true},
				{enum.IntegrationStatusError, "error", true},
				{enum.IntegrationStatusAuthRequired, "auth_required", true},
				{enum.IntegrationStatusRegRequired, "reg_required", true},
			},
		},
		{
			name:    "startup_stale",
			last:    stale,
			startup: true,
			cases: []statusCase{
				{enum.IntegrationStatusUnknown, "unknown", true},
				{enum.IntegrationStatusPending, "pending", true},
				{enum.IntegrationStatusDisabled, "disabled", false}, // only false for disabled
				{enum.IntegrationStatusDisconnected, "disconnected", true},
				{enum.IntegrationStatusInitializing, "initializing", true},
				{enum.IntegrationStatusConnected, "connected", true},
				{enum.IntegrationStatusError, "error", true},
				{enum.IntegrationStatusAuthRequired, "auth_required", true},
				{enum.IntegrationStatusRegRequired, "reg_required", true},
			},
		},
		{
			name:    "startup_none",
			last:    none,
			startup: true,
			cases: []statusCase{
				{enum.IntegrationStatusUnknown, "unknown", true},
				{enum.IntegrationStatusPending, "pending", true},
				{enum.IntegrationStatusDisabled, "disabled", false}, // only false for disabled
				{enum.IntegrationStatusDisconnected, "disconnected", true},
				{enum.IntegrationStatusInitializing, "initializing", true},
				{enum.IntegrationStatusConnected, "connected", true},
				{enum.IntegrationStatusError, "error", true},
				{enum.IntegrationStatusAuthRequired, "auth_required", true},
				{enum.IntegrationStatusRegRequired, "reg_required", true},
			},
		},
		{
			name:    "periodic_fresh",
			last:    fresh,
			startup: false,
			cases: []statusCase{
				// always queue unknown, pending, disconnected
				{enum.IntegrationStatusUnknown, "unknown", true},
				{enum.IntegrationStatusPending, "pending", true},
				{enum.IntegrationStatusDisabled, "disabled", false},
				{enum.IntegrationStatusDisconnected, "disconnected", true},
				{enum.IntegrationStatusInitializing, "initializing", false},
				{enum.IntegrationStatusConnected, "connected", false},
				{enum.IntegrationStatusError, "error", false},
				{enum.IntegrationStatusAuthRequired, "auth_required", false},
				{enum.IntegrationStatusRegRequired, "reg_required", false},
			},
		},
		{
			name:    "periodic_stale",
			last:    stale,
			startup: false,
			cases: []statusCase{
				// never queue disabled, error, auth_required, reg_required
				{enum.IntegrationStatusUnknown, "unknown", true},
				{enum.IntegrationStatusPending, "pending", true},
				{enum.IntegrationStatusDisabled, "disabled", false},
				{enum.IntegrationStatusDisconnected, "disconnected", true},
				{enum.IntegrationStatusInitializing, "initializing", true},
				{enum.IntegrationStatusConnected, "connected", true},
				{enum.IntegrationStatusError, "error", false},
				{enum.IntegrationStatusAuthRequired, "auth_required", false},
				{enum.IntegrationStatusRegRequired, "reg_required", false},
			},
		},
		{
			name:    "periodic_none",
			last:    none,
			startup: false,
			cases: []statusCase{
				// never queue disabled, error, auth_required, reg_required
				{enum.IntegrationStatusUnknown, "unknown", true},
				{enum.IntegrationStatusPending, "pending", true},
				{enum.IntegrationStatusDisabled, "disabled", false},
				{enum.IntegrationStatusDisconnected, "disconnected", true},
				{enum.IntegrationStatusInitializing, "initializing", true},
				{enum.IntegrationStatusConnected, "connected", true},
				{enum.IntegrationStatusError, "error", false},
				{enum.IntegrationStatusAuthRequired, "auth_required", false},
				{enum.IntegrationStatusRegRequired, "reg_required", false},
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

// newDoIntegrationUpdatesTestTxn returns a [mock.Tx] with no-op On* hooks for every
// MCP tool/resource/prompt mutator plus [mock.Tx.OnUpdateIntegration], so
// [IntegrationRefreshTask.doIntegrationUpdates] can run without panicking when a path
// is exercised; tests assert how often each method was called via [mock.Tx.AssertCalls].
func newDoIntegrationUpdatesTestTxn(t *testing.T) *mock.Tx {
	t.Helper()
	tx := mock.NewTx(nil)
	tx.OnUpdateIntegration = func(*models.Integration) error { return nil }
	tx.OnCreateMCPTool = func(*models.MCPTool) error { return nil }
	tx.OnUpdateMCPTool = func(*models.MCPTool) error { return nil }
	tx.OnDeleteMCPTool = func(ulid.ULID) error { return nil }
	tx.OnCreateMCPResource = func(*models.MCPResource) error { return nil }
	tx.OnUpdateMCPResource = func(*models.MCPResource) error { return nil }
	tx.OnDeleteMCPResource = func(ulid.ULID) error { return nil }
	tx.OnCreateMCPPrompt = func(*models.MCPPrompt) error { return nil }
	tx.OnUpdateMCPPrompt = func(*models.MCPPrompt) error { return nil }
	tx.OnDeleteMCPPrompt = func(ulid.ULID) error { return nil }
	return tx
}
