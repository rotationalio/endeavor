package txn

import "go.rtnl.ai/endeavor/pkg/store/models/v1"

// Backup and restore use Iterate/Load on an open transaction (see Store.Begin from
// the store package), not as methods on Store itself. Callers begin a postgres tx with
// the desired isolation, then run the archive pipeline inside it.

// RestoreMode selects how [Txn.Load] applies rows during restore.
type RestoreMode int

const (
	// ModeRequireEmpty inserts into empty tables; any conflict aborts the transaction.
	ModeRequireEmpty RestoreMode = iota
	// ModeTruncateReplace truncates all backup tables in the registry, then inserts.
	ModeTruncateReplace
	// ModeUpsert inserts or updates on the primary key columns for the table.
	ModeUpsert
	// ModeSkipExisting inserts and ignores rows whose primary key already exists.
	ModeSkipExisting
)

// RowVisitor receives each model row while streaming a backup table scan.
type RowVisitor func(m models.Model) error
