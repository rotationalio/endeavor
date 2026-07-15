//go:build legacy_backup

// FIXME: (v2-store) legacy backup/restore coverage retained until a storev2 archive fixture replaces it.

package backup_test

// End-to-end backup and restore using a fake [store.Store] that implements
// [endb.SnapshotStore] and [endb.RestoreStore] via [mock.Store] / [mock.Tx], with no Postgres.

import (
	"bytes"
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/endb"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

// ============================================================
// Tests
// ============================================================

// TestFakeEndbBackupRestoreRoundTrip runs [backup.Backuper] then [backup.Restorer] against a
// fake [store.Store] that implements [endb.SnapshotStore] / [endb.RestoreStore] only via mocks,
// with no Postgres driver or SQL operations.
//
// The purpose of this test is to verify that the backup and restore processes do not
// internalize any DB-specific logic and to flex the backup and restore code paths.
func TestFakeEndbBackupRestoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	const schemaVersion = 7

	st := newFakeEndbStore(t, schemaVersion)

	var zipBuf bytes.Buffer
	var err error
	_, err = (&backup.Backuper{
		Store:         st,
		IncludeMedia:  false,
		SourceDSNHint: "",
	}).Run(ctx, &zipBuf)
	require.NoError(t, err)

	ra := bytes.NewReader(zipBuf.Bytes())
	var rep *backup.ValidateReport
	rep, err = (&backup.Restorer{
		Store:  st,
		Mode:   txn.ModeRequireEmpty,
		DryRun: false,
	}).Run(ctx, ra, int64(zipBuf.Len()))
	require.NoError(t, err)
	require.NotNil(t, rep)
	require.True(t, rep.OK)

	require.True(t, st.mvRefreshed, "expected post-commit RefreshDashboardSummary")
}

// ============================================================
// Fake endb store
// ============================================================

// fakeEndbStore is a [store.Store] ([*mock.Store] embedded) that also implements
// [endb.SnapshotStore] and [endb.RestoreStore] without Postgres.
type fakeEndbStore struct {
	*mock.Store
	schemaVersion int
	mvRefreshed   bool
}

// newFakeEndbStore returns an in-memory [mock.Store] wrapped with [endb] snapshot/restore hooks.
func newFakeEndbStore(t *testing.T, schemaVersion int) *fakeEndbStore {
	t.Helper()
	var ms *mock.Store
	var err error
	ms, err = mock.Open(nil)
	require.NoError(t, err)
	return &fakeEndbStore{Store: ms, schemaVersion: schemaVersion}
}

// snapshotTx wraps [mock.Tx] for snapshot backup; [MaxMigrationID] supplies manifest schema_version.
type snapshotTx struct {
	*mock.Tx
	schemaVersion int
}

// MaxMigrationID returns the configured schema version for the backup manifest.
func (t *snapshotTx) MaxMigrationID() (int, error) {
	return t.schemaVersion, nil
}

// restoreTx wraps [mock.Tx] with no-op [endb.RestoreTxn] primitives.
type restoreTx struct {
	*mock.Tx
}

// DeferReferentialConstraints is a no-op for the fake (no SQL session state).
func (t *restoreTx) DeferReferentialConstraints(_ context.Context) error {
	return nil
}

// TruncateRegistryTables is a no-op for the fake.
func (t *restoreTx) TruncateRegistryTables(_ context.Context) error {
	return nil
}

// AssertRegistryTablesEmpty is a no-op for the fake (restore uses require-empty without row checks here).
func (t *restoreTx) AssertRegistryTablesEmpty(_ context.Context) error {
	return nil
}

// SetMediaURI is a no-op for the fake (this test does not include media payloads).
func (t *restoreTx) SetMediaURI(_ context.Context, _ ulid.ULID, _ string) error {
	return nil
}

// BeginSnapshotTx implements [endb.SnapshotStore].
func (s *fakeEndbStore) BeginSnapshotTx(_ context.Context) (endb.SnapshotTxn, error) {
	tx := mock.NewTx(&sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	tx.OnIterate = func(_ context.Context, _ string, _ txn.RowVisitor) error {
		return nil
	}
	return &snapshotTx{Tx: tx, schemaVersion: s.schemaVersion}, nil
}

// MaxMigrationSchemaID implements [endb.RestoreStore].
func (s *fakeEndbStore) MaxMigrationSchemaID(_ context.Context) (int, error) {
	return s.schemaVersion, nil
}

// BeginRestoreTx implements [endb.RestoreStore].
func (s *fakeEndbStore) BeginRestoreTx(_ context.Context) (endb.RestoreTxn, error) {
	tx := mock.NewTx(store.WriteOpts)
	tx.OnLoad = func(_ context.Context, _ string, _ txn.RestoreMode, _ models.Model) error {
		return nil
	}
	return &restoreTx{Tx: tx}, nil
}

// RefreshDashboardSummary implements [endb.RestoreStore]; records that post-commit refresh ran.
func (s *fakeEndbStore) RefreshDashboardSummary(_ context.Context) error {
	s.mvRefreshed = true
	return nil
}
