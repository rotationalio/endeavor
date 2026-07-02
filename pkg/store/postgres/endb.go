package postgres

// Postgres implementations of [endb.SnapshotStore], [endb.SnapshotTxn], [endb.RestoreStore], and
// [endb.RestoreTxn] for logical .endb backup and restore ([go.rtnl.ai/endeavor/pkg/backup]).

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/endb"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Snapshot backup ([endb.SnapshotStore] / [endb.SnapshotTxn])
//=============================================================================

// rrSnapshotBeginner is the subset of API required to open a snapshot transaction without importing
// the full store package (import cycle with [go.rtnl.ai/endeavor/pkg/store]).
type rrSnapshotBeginner interface {
	Begin(context.Context, *sql.TxOptions) (txn.Txn, error)
}

// BeginSnapshotTx implements [endb.SnapshotStore].
func (s *Store) BeginSnapshotTx(ctx context.Context) (endb.SnapshotTxn, error) {
	return beginRRSnapshot(ctx, s)
}

// beginRRSnapshot starts a REPEATABLE READ read-only transaction for a consistent snapshot.
func beginRRSnapshot(ctx context.Context, st rrSnapshotBeginner) (*Tx, error) {
	tx, err := st.Begin(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	ptx, ok := tx.(*Tx)
	if !ok {
		_ = tx.Rollback()
		return nil, fmt.Errorf("postgres: repeatable-read snapshot requires a postgres-backed store")
	}
	return ptx, nil
}

//=============================================================================
// Restore ([endb.RestoreStore] / [endb.RestoreTxn])
//=============================================================================

// MaxMigrationSchemaID implements [endb.RestoreStore].
func (s *Store) MaxMigrationSchemaID(ctx context.Context) (int, error) {
	return s.MaxMigrationID(ctx)
}

// BeginRestoreTx implements [endb.RestoreStore].
func (s *Store) BeginRestoreTx(ctx context.Context) (endb.RestoreTxn, error) {
	tx, err := s.BeginTx(ctx, WriteOpts)
	if err != nil {
		return nil, err
	}
	return tx, nil
}

// DeferReferentialConstraints implements [endb.RestoreTxn] for Postgres (DEFERRED constraints).
func (t *Tx) DeferReferentialConstraints(ctx context.Context) error {
	_ = ctx
	_, err := t.Exec("SET CONSTRAINTS ALL DEFERRED")
	return err
}

// TruncateRegistryTables implements [endb.RestoreTxn] using TRUNCATE ... CASCADE over registry tables.
func (t *Tx) TruncateRegistryTables(ctx context.Context) error {
	_ = ctx
	parts := make([]string, 0, len(models.Registry()))
	for _, e := range models.Registry() {
		parts = append(parts, pgx.Identifier{e.Table}.Sanitize())
	}
	q := "TRUNCATE TABLE " + strings.Join(parts, ", ") + " CASCADE"
	_, err := t.Exec(q)
	return err
}

// AssertRegistryTablesEmpty implements [endb.RestoreTxn].
func (t *Tx) AssertRegistryTablesEmpty(ctx context.Context) error {
	_ = ctx
	for _, e := range models.Registry() {
		var n int
		q := fmt.Sprintf(`SELECT COUNT(*) FROM %s`, pgx.Identifier{e.Table}.Sanitize())
		if err := t.QueryRow(q).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%w: table %s has %d rows", errors.ErrTargetNotEmpty, e.Table, n)
		}
	}
	return nil
}

// SetMediaURI implements [endb.RestoreTxn] for Postgres ($n placeholders).
func (t *Tx) SetMediaURI(ctx context.Context, id ulid.ULID, uri string) error {
	_ = ctx
	_, err := t.Exec(`UPDATE media_v1 SET uri = $1 WHERE id = $2`, uri, id)
	return err
}

var (
	_ endb.SnapshotStore = (*Store)(nil)
	_ endb.SnapshotTxn   = (*Tx)(nil)
	_ endb.RestoreStore  = (*Store)(nil)
	_ endb.RestoreTxn    = (*Tx)(nil)
)
