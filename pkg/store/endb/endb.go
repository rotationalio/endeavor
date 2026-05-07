// Package endb defines optional [go.rtnl.ai/endeavor/pkg/store.Store] capabilities for Endeavor
// .endb logical backup and restore. [go.rtnl.ai/endeavor/pkg/backup] type-asserts to these
// interfaces; Postgres implements them in [go.rtnl.ai/endeavor/pkg/store/postgres]. This package
// stays free of [go.rtnl.ai/endeavor/pkg/backup] so [go.rtnl.ai/endeavor/pkg/store/postgres] does
// not create an import cycle with [go.rtnl.ai/endeavor/pkg/store].
package endb

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Snapshot backup (logical read snapshot + schema id in one transaction)
//=============================================================================

// SnapshotTxn is a read transaction used for backup: full [txn.Txn] plus migration id for the
// manifest schema_version field.
type SnapshotTxn interface {
	txn.Txn
	MaxMigrationID() (int, error)
}

// SnapshotStore is implemented by stores that support logical .endb backup. Callers type-assert
// from [go.rtnl.ai/endeavor/pkg/store.Store].
type SnapshotStore interface {
	BeginSnapshotTx(ctx context.Context) (SnapshotTxn, error)
}

//=============================================================================
// Restore (.endb archive apply in one write transaction + post-commit refresh)
//=============================================================================

// RestoreTxn is the write transaction used for restore: registry [txn.Txn.Load] plus backend
// primitives for deferred FK checks, truncate, empty checks, and media URI backfill.
type RestoreTxn interface {
	txn.Txn
	DeferReferentialConstraints(ctx context.Context) error
	TruncateRegistryTables(ctx context.Context) error
	AssertRegistryTablesEmpty(ctx context.Context) error
	SetMediaURI(ctx context.Context, id ulid.ULID, uri string) error
}

// RestoreStore is implemented by stores that support .endb restore. Callers type-assert from
// [go.rtnl.ai/endeavor/pkg/store.Store].
type RestoreStore interface {
	MaxMigrationSchemaID(ctx context.Context) (int, error)
	BeginRestoreTx(ctx context.Context) (RestoreTxn, error)
	RefreshDashboardSummary(ctx context.Context) error
}
